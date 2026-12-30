package tarefa

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Fase "docs" (spec 100, parte B): cada passo é um Doc do ClickUp (API v3, em markdown). O que pode entrar (docEntra) tem
// cada página guardada como .md em midias e no mapa (doc e pagina_doc) e, se o pai do Doc (tarefa, lista ou pasta) tem um
// cliente só, vai para a pasta dele. O cursor guarda o cursor da busca de Docs e o último Doc feito naquela página da
// busca. Chamadas ao ClickUp e à porta da pasta ficam fora da transação.

const (
	tipoMapaDoc       = "doc"
	tipoMapaPaginaDoc = "pagina_doc"
	mimePaginaDoc     = "text/plain"

	docsForaDaMemoria   = "memoria-travada"
	motivoForaDaMemoria = "entrou no NM e ficou fora da memória do Caco por cliente com o processamento travado: %d Docs"
)

// docsDoClickUp é a página da busca de Docs lida nesta rodada: o cursor que a trouxe, os Docs e o cursor seguinte.
type docsDoClickUp struct {
	arquivados bool
	cursor     string
	docs       []clickup.Doc
	proximo    string
}

// importarDocs é o rodar da fase: um Doc por passo; acaba depois do último Doc da última página da busca.
func importarDocs(ctx context.Context, e *execucao) (bool, error) {
	if e.docs == nil || e.docs.cursor != e.cursor.BuscaDocs || e.docs.arquivados != e.cursor.Arquivados {
		recusou, err := e.lerDocs(ctx, e.cursor.BuscaDocs, e.cursor.Arquivados)
		if recusou || err != nil {
			return recusou, err
		}
	}
	i := 0
	if e.cursor.Doc != "" {
		i = slices.IndexFunc(e.docs.docs, func(d clickup.Doc) bool { return string(d.ID) == e.cursor.Doc }) + 1
	}
	if i >= len(e.docs.docs) {
		switch {
		case e.docs.proximo != "":
			return false, e.gravar(ctx, cursorImportacao{Fase: faseDocs, BuscaDocs: e.docs.proximo, Arquivados: e.docs.arquivados}, nil)
		case !e.docs.arquivados:
			return false, e.gravar(ctx, cursorImportacao{Fase: faseDocs, Arquivados: true}, nil)
		}
		return true, nil
	}
	d := e.docs.docs[i]
	proximo := cursorImportacao{Fase: faseDocs, BuscaDocs: e.docs.cursor, Doc: string(d.ID), Arquivados: e.docs.arquivados}
	return false, e.importarDoc(ctx, d, proximo)
}

// lerDocs lê uma página da busca; o ClickUp recusando (plano sem a API v3 de Docs) vai para o relatório e a fase acaba.
func (e *execucao) lerDocs(ctx context.Context, cursor string, arquivados bool) (recusou bool, err error) {
	docs, proximo, err := e.cliente.Docs(ctx, e.workspaceID, cursor, arquivados)
	if r, ok := errors.AsType[*clickup.ErrResposta](err); ok {
		e.relatorio.falhou(falhaImportacao{Tipo: tipoMapaDoc, IDExterno: e.workspaceID,
			Motivo: fmt.Sprintf("a API de Docs do ClickUp não está disponível (%d)", r.Status)})
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("docs do ClickUp: %w", err)
	}
	e.docs = &docsDoClickUp{arquivados: arquivados, cursor: cursor, docs: docs, proximo: proximo}
	return false, nil
}

// importarDoc guarda as páginas do Doc que entra, leva todas à pasta do cliente e só então avança o cursor: se o job cair
// no meio, a próxima execução refaz o Doc sem guardar nada de novo.
func (e *execucao) importarDoc(ctx context.Context, d clickup.Doc, proximo cursorImportacao) error {
	cliente, entra, err := e.docEntra(ctx, d)
	if err != nil {
		return err
	}
	if !entra {
		return e.gravar(ctx, proximo, nil)
	}
	paginas, err := lerPaginasDoDoc(ctx, e, d)
	if err != nil {
		return err
	}
	if len(paginas) == 0 {
		return e.gravar(ctx, proximo, nil)
	}
	e.relatorio.anotarPaginas(d, paginas)
	travado, err := docTravado(ctx, e, d, cliente)
	if err != nil {
		return err
	}
	if err := e.guardarPaginas(ctx, d, paginas, cliente, travado); err != nil {
		return err
	}
	if err := e.levarAPasta(ctx, d, paginas, cliente); err != nil {
		return err
	}
	if travado { // só aqui: guardarPaginas grava com o cursor deste Doc, e a repetição do passo contaria de novo
		somarNoAviso(e.relatorio, falhaImportacao{Tipo: tipoMapaDoc, IDExterno: docsForaDaMemoria, Nome: "Memória do Caco"}, motivoForaDaMemoria, 1)
	}
	for _, p := range paginas {
		apontarCorte(e, falhaImportacao{Tipo: tipoMapaPaginaDoc, IDExterno: string(p.ID), Nome: p.Nome}, nomeInteiroDaPagina(d.Nome, p.Nome), maxNomePaginaDoc)
	}
	e.somarTotal(tipoMapaDoc, 1)
	e.contagem(tipoMapaDoc).Feitos++
	return e.gravar(ctx, proximo, nil)
}

// lerPaginasDoDoc devolve as páginas que viram arquivo; nenhuma quando o ClickUp recusa, com a falha no relatório.
func lerPaginasDoDoc(ctx context.Context, e *execucao, d clickup.Doc) ([]clickup.PaginaDoc, error) {
	paginas, err := e.cliente.PaginasDoDoc(ctx, e.workspaceID, string(d.ID))
	if r, ok := errors.AsType[*clickup.ErrResposta](err); ok {
		e.relatorio.falhou(falhaImportacao{Tipo: tipoMapaDoc, IDExterno: string(d.ID),
			Motivo: fmt.Sprintf("o ClickUp não entregou as páginas do Doc (%d)", r.Status)})
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("páginas do Doc: %w", err)
	}
	// do Doc arquivado vêm as páginas arquivadas junto; do ativo, só as ativas; a página sem texto não vira arquivo
	return slices.DeleteFunc(paginas, func(p clickup.PaginaDoc) bool {
		return p.Apagada || (p.Arquivada && !d.Arquivado) || strings.TrimSpace(p.Conteudo) == ""
	}), nil
}

// guardarPaginas guarda em midias e no mapa as páginas novas ou mudadas desde a última gravação. A memória vai antes: se o
// job cair, a página ainda conta como mudada e volta a ser mandada.
func (e *execucao) guardarPaginas(ctx context.Context, d clickup.Doc, paginas []clickup.PaginaDoc, cliente pgtype.UUID, travado bool) error {
	mudadas, err := e.paginasMudadas(ctx, paginas)
	if err != nil {
		return err
	}
	if !travado {
		if err := e.memorizarPaginas(ctx, d, paginas, mudadas, cliente); err != nil {
			return err
		}
	}
	if len(mudadas) == 0 {
		return nil
	}
	var velhas []pgtype.UUID
	err = e.gravar(ctx, e.cursor, func(tx pgx.Tx) error {
		q := db.New(tx)
		var primeira pgtype.UUID
		novas := map[pgtype.UUID]pgtype.UUID{}
		for _, m := range mudadas {
			id, err := e.guardarPagina(ctx, tx, d, m)
			if err != nil {
				return err
			}
			if !primeira.Valid {
				primeira = id
			}
			if m.velha.Valid {
				novas[m.velha] = id
			}
		}
		if velhas, err = e.trocarPaginas(ctx, tx, cliente, novas); err != nil {
			return err
		}
		ja, err := e.doMapa(ctx, q, tipoMapaDoc, []string{string(d.ID)})
		if err != nil {
			return err
		}
		_, existe := ja[string(d.ID)]
		e.relatorio.contar(tipoMapaDoc, !existe)
		// o Doc aponta para a mídia da primeira página gravada
		return e.mapear(ctx, q, tipoMapaDoc, []string{string(d.ID)}, []pgtype.UUID{primeira})
	})
	if err != nil {
		return err
	}
	RemoverArquivos(ctx, e.arquivos, e.tenant, velhas)
	return nil
}

func (e *execucao) guardarPagina(ctx context.Context, tx pgx.Tx, d clickup.Doc, m paginaMudada) (pgtype.UUID, error) {
	id, err := e.arquivos.GuardarAvulsa(ctx, tx, e.tenant, []byte(m.pagina.Conteudo), mimePaginaDoc, nomeDaPaginaDoc(d.Nome, m.pagina.Nome))
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("guardar página de Doc: %w", err)
	}
	e.somarTotal(tipoMapaPaginaDoc, 1)
	e.contar(tipoMapaPaginaDoc, !m.velha.Valid)
	return id, e.mapear(ctx, db.New(tx), tipoMapaPaginaDoc, []string{string(m.pagina.ID)}, []pgtype.UUID{id})
}

// paginaMudada é a página que ainda não está no mapa ou que o ClickUp atualizou depois da última gravação; velha é a mídia
// que o mapa aponta, inválida na página nova.
type paginaMudada struct {
	pagina clickup.PaginaDoc
	velha  pgtype.UUID
}

func (e *execucao) paginasMudadas(ctx context.Context, paginas []clickup.PaginaDoc) ([]paginaMudada, error) {
	externos := make([]string, 0, len(paginas))
	for _, p := range paginas {
		externos = append(externos, string(p.ID))
	}
	linhas, err := db.New(e.banco).MapaDatadoDosExternos(ctx, db.MapaDatadoDosExternosParams{
		TenantID: e.tenant, Fonte: FonteClickUp, Tipo: tipoMapaPaginaDoc, IdsExternos: externos,
	})
	if err != nil {
		return nil, fmt.Errorf("mapa das páginas de Doc: %w", err)
	}
	gravadas := make(map[string]db.MapaDatadoDosExternosRow, len(linhas))
	for _, l := range linhas {
		gravadas[l.IDExterno] = l
	}
	var mudadas []paginaMudada
	for _, p := range paginas {
		gravada, ja := gravadas[string(p.ID)]
		if ja && int64(p.Atualizada) <= gravada.AtualizadoEm.Time.UnixMilli() {
			continue
		}
		mudadas = append(mudadas, paginaMudada{pagina: p, velha: gravada.IDInterno})
	}
	return mudadas, nil
}

// levarAPasta põe na pasta do cliente todas as páginas do Doc, não só as mudadas: a que já está lá não repete, e entram a
// que uma queda deixou de fora e as do Doc que só agora ganhou cliente (spec 100, item 8).
func (e *execucao) levarAPasta(ctx context.Context, d clickup.Doc, paginas []clickup.PaginaDoc, cliente pgtype.UUID) error {
	if !cliente.Valid {
		e.relatorio.docSemPasta(d.Nome, urlNoClickUp(e.workspaceID, tipoMapaDoc, string(d.ID), ""))
		return nil
	}
	externos := make([]string, len(paginas))
	for i, p := range paginas {
		externos[i] = string(p.ID)
	}
	midias, err := e.doMapa(ctx, db.New(e.banco), tipoMapaPaginaDoc, externos)
	if err != nil {
		return err
	}
	anexos := make([]AnexoDaPasta, len(paginas))
	for i, p := range paginas {
		anexos[i] = AnexoDaPasta{MidiaID: midias[externos[i]], Nome: nomeDaPaginaDoc(d.Nome, p.Nome)}
	}
	if _, err := e.pasta.AnexarNaPasta(ctx, e.tenant, cliente, AutorPasta{UsuarioID: e.criadaPor}, anexos); err != nil {
		return fmt.Errorf("pôr Doc na pasta do cliente: %w", err)
	}
	e.relatorio.somarDocNaPasta()
	return nil
}

// memorizarPaginas manda as páginas mudadas à memória do Caco (do cliente ou interna), só com indexar_no_caco. Sem marco (a
// primeira rodada e o "Reler tudo") manda todas: quem liga a memória depois leva o que já veio, e a igual não duplica lá.
func (e *execucao) memorizarPaginas(ctx context.Context, d clickup.Doc, paginas []clickup.PaginaDoc, mudadas []paginaMudada, cliente pgtype.UUID) error {
	if !e.indexar || e.pasta == nil {
		return nil
	}
	if !e.marco.IsZero() {
		paginas = nil
		for _, m := range mudadas {
			paginas = append(paginas, m.pagina)
		}
	}
	for _, p := range paginas {
		mem := MemoriaDaPasta{ClienteID: cliente, Nome: nomeDaPaginaDoc(d.Nome, p.Nome), Dados: []byte(p.Conteudo)}
		if err := e.pasta.Memorizar(ctx, e.tenant, AutorPasta{UsuarioID: e.criadaPor}, mem); err != nil {
			return fmt.Errorf("memorizar página de Doc: %w", err)
		}
	}
	return nil
}

const maxNomePaginaDoc = nomeAnexoMax - len(".md")

// nomeDaPaginaDoc é "<Doc> · <página>.md"; o corte vem antes do ".md", sem o qual a memória do Caco recusa o arquivo.
func nomeDaPaginaDoc(doc, pagina string) string {
	nome, _ := CortarRunas(nomeInteiroDaPagina(doc, pagina), maxNomePaginaDoc)
	return NomeDoAnexo(nome + ".md")
}

// nomeInteiroDaPagina é o nome original, sem barra (que o nome de anexo cortaria).
func nomeInteiroDaPagina(doc, pagina string) string {
	nome := strings.ReplaceAll(strings.TrimSpace(doc)+" · "+strings.TrimSpace(pagina), "/", "-")
	return strings.TrimSuffix(nome, ".md")
}
