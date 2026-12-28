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

// Fase "docs" (spec 100, parte B): cada passo lê as páginas de um Doc do ClickUp (API v3, em markdown), guarda cada
// uma como .md em midias e no mapa (doc e pagina_doc) e, se o pai do Doc (tarefa, lista ou pasta) tem um cliente só,
// põe as páginas na pasta dele; o resto conta como "doc sem cliente". O Doc de espaço privado não entra: vai para o
// relatório com o motivo. O cursor guarda o cursor da busca de Docs e o
// último Doc feito naquela página da busca. Chamadas ao ClickUp e à porta da pasta ficam fora da transação.

const (
	tipoMapaDoc       = "doc"
	tipoMapaPaginaDoc = "pagina_doc"
	mimePaginaDoc     = "text/plain"
)

// docsDoClickUp é a página da busca de Docs lida nesta rodada: o cursor que a trouxe, os Docs e o cursor seguinte.
type docsDoClickUp struct {
	arquivados bool
	cursor     string
	docs       []clickup.Doc
	proximo    string
}

// paginaGuardada é a página de Doc já guardada em midias, à espera do mapa.
type paginaGuardada struct {
	externo string
	midia   pgtype.UUID
	novo    bool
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
	e.somarTotal(tipoMapaDoc, len(docs))
	e.docs = &docsDoClickUp{arquivados: arquivados, cursor: cursor, docs: docs, proximo: proximo}
	return false, nil
}

// importarDoc confere o lugar do Doc, lê as páginas, guarda as novas ou mudadas, liga à pasta do cliente e só então grava o mapa e o cursor.
func (e *execucao) importarDoc(ctx context.Context, d clickup.Doc, proximo cursorImportacao) error {
	cliente, motivo, err := e.clienteDoDoc(ctx, d.Pai)
	if err != nil {
		return err
	}
	if motivo != "" {
		e.relatorio.falhou(falhaImportacao{Tipo: tipoMapaDoc, IDExterno: string(d.ID), Nome: d.Nome, Motivo: motivo})
		return e.gravar(ctx, proximo, nil)
	}
	paginas, err := e.cliente.PaginasDoDoc(ctx, e.workspaceID, string(d.ID))
	if r, ok := errors.AsType[*clickup.ErrResposta](err); ok {
		e.relatorio.falhou(falhaImportacao{Tipo: tipoMapaDoc, IDExterno: string(d.ID), Nome: d.Nome,
			Motivo: fmt.Sprintf("o ClickUp não entregou as páginas do Doc (%d)", r.Status)})
		return e.gravar(ctx, proximo, nil)
	}
	if err != nil {
		return fmt.Errorf("páginas do Doc: %w", err)
	}
	// do Doc arquivado vêm as páginas arquivadas junto; do ativo, só as ativas
	paginas = slices.DeleteFunc(paginas, func(p clickup.PaginaDoc) bool { return p.Apagada || (p.Arquivada && !d.Arquivado) })
	e.somarTotal(tipoMapaPaginaDoc, len(paginas))
	guardadas, err := e.guardarPaginas(ctx, d, paginas, cliente)
	if err != nil {
		return err
	}
	novo := true
	err = e.gravar(ctx, proximo, func(tx pgx.Tx) error {
		q := db.New(tx)
		ja, err := e.doMapa(ctx, q, tipoMapaDoc, []string{string(d.ID)})
		if err != nil {
			return err
		}
		_, existe := ja[string(d.ID)]
		novo = !existe
		// o Doc aponta para a mídia da primeira página gravada; sem página nova, fica o que já estava
		if len(guardadas) > 0 {
			if err := e.mapear(ctx, q, tipoMapaDoc, []string{string(d.ID)}, []pgtype.UUID{guardadas[0].midia}); err != nil {
				return err
			}
		}
		for _, g := range guardadas {
			if err := e.mapear(ctx, q, tipoMapaPaginaDoc, []string{g.externo}, []pgtype.UUID{g.midia}); err != nil {
				return err
			}
			e.contar(tipoMapaPaginaDoc, g.novo)
		}
		return nil
	})
	if err != nil {
		return err
	}
	e.contar(tipoMapaDoc, novo)
	return nil
}

// guardarPaginas guarda em midias as páginas novas ou mudadas desde a última gravação no mapa, as põe na pasta do
// cliente (se houver) e, com indexar_no_caco, na memória do Caco. Conta o Doc na pasta ou sem cliente.
func (e *execucao) guardarPaginas(ctx context.Context, d clickup.Doc, paginas []clickup.PaginaDoc, cliente pgtype.UUID) ([]paginaGuardada, error) {
	mudadas, err := e.paginasMudadas(ctx, paginas)
	if err != nil {
		return nil, err
	}
	var guardadas []paginaGuardada
	var naPasta []AnexoDaPasta
	err = e.gravar(ctx, e.cursor, func(tx pgx.Tx) error {
		for _, m := range mudadas {
			nome := nomeDaPaginaDoc(d.Nome, m.pagina.Nome)
			id, err := e.arquivos.GuardarAvulsa(ctx, tx, e.tenant, []byte(m.pagina.Conteudo), mimePaginaDoc, nome)
			if err != nil {
				return fmt.Errorf("guardar página de Doc: %w", err)
			}
			guardadas = append(guardadas, paginaGuardada{externo: string(m.pagina.ID), midia: id, novo: m.novo})
			naPasta = append(naPasta, AnexoDaPasta{MidiaID: id, Nome: nome})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if err := e.levarAPasta(ctx, d, cliente, naPasta, mudadas); err != nil {
		return nil, err
	}
	return guardadas, nil
}

// paginaMudada é a página que ainda não está no mapa ou que o ClickUp atualizou depois da última gravação.
type paginaMudada struct {
	pagina clickup.PaginaDoc
	novo   bool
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
	gravadas := make(map[string]int64, len(linhas))
	for _, l := range linhas {
		gravadas[l.IDExterno] = l.AtualizadoEm.Time.UnixMilli()
	}
	var mudadas []paginaMudada
	for _, p := range paginas {
		em, ja := gravadas[string(p.ID)]
		if ja && int64(p.Atualizada) <= em {
			continue
		}
		mudadas = append(mudadas, paginaMudada{pagina: p, novo: !ja})
	}
	return mudadas, nil
}

// levarAPasta põe as páginas na pasta do cliente e, com indexar_no_caco, na memória (do cliente ou interna).
func (e *execucao) levarAPasta(ctx context.Context, d clickup.Doc, cliente pgtype.UUID, anexos []AnexoDaPasta, mudadas []paginaMudada) error {
	autor := AutorPasta{UsuarioID: e.criadaPor}
	if !cliente.Valid {
		e.relatorio.somarDocSemCliente()
	} else {
		if len(anexos) > 0 {
			if _, err := e.pasta.AnexarNaPasta(ctx, e.tenant, cliente, autor, anexos); err != nil {
				return fmt.Errorf("pôr Doc na pasta do cliente: %w", err)
			}
		}
		e.relatorio.somarDocNaPasta()
	}
	if !e.indexar || e.pasta == nil {
		return nil
	}
	for i, m := range mudadas {
		mem := MemoriaDaPasta{ClienteID: cliente, Nome: anexos[i].Nome, Dados: []byte(m.pagina.Conteudo)}
		if err := e.pasta.Memorizar(ctx, e.tenant, autor, mem); err != nil {
			return fmt.Errorf("memorizar página de Doc: %w", err)
		}
	}
	return nil
}

// clienteDoDoc devolve o cliente do pai do Doc quando ele é um só e autorizado; vazio quando não há porta, o pai é
// espaço ou workspace, não tem cliente ou tem mais de um (dúvida não liga). Com motivo, o Doc não pode entrar: a pasta
// do cliente e a memória do Caco são de toda a equipe, e o lugar dele é privado ou não se sabe qual é.
func (e *execucao) clienteDoDoc(ctx context.Context, pai clickup.PaiDoDoc) (cliente pgtype.UUID, motivo string, err error) {
	tipos := map[clickup.TipoDoPai]string{clickup.PaiTarefa: "tarefa", clickup.PaiLista: "lista", clickup.PaiPasta: "pasta",
		clickup.PaiEspaco: "espaco"}
	tipo, ok := tipos[pai.Tipo]
	if !ok {
		return pgtype.UUID{}, "", nil
	}
	q := db.New(e.banco)
	ja, err := e.doMapa(ctx, q, tipo, []string{string(pai.ID)})
	if err != nil {
		return pgtype.UUID{}, "", err
	}
	refs, err := q.AcessoDasRefs(ctx, db.AcessoDasRefsParams{TenantID: e.tenant, Ids: []pgtype.UUID{ja[string(pai.ID)]}})
	if err != nil {
		return pgtype.UUID{}, "", fmt.Errorf("espaço do pai do Doc: %w", err)
	}
	if len(refs) == 0 {
		return pgtype.UUID{}, "o lugar do Doc no ClickUp não foi importado", nil
	}
	if refs[0].EspacoPrivado {
		return pgtype.UUID{}, "Doc de espaço privado: a pasta do cliente é aberta a toda a equipe", nil
	}
	if e.pasta == nil || tipo == "espaco" {
		return pgtype.UUID{}, "", nil
	}
	cliente, err = e.clienteDoLugar(ctx, q, tipo, ja[string(pai.ID)])
	return cliente, "", err
}

// clienteDoLugar é o cliente das tarefas do lugar, quando é um só e autorizado.
func (e *execucao) clienteDoLugar(ctx context.Context, q *db.Queries, tipo string, interno pgtype.UUID) (pgtype.UUID, error) {
	p := db.ClientesDoLugarImportadoParams{TenantID: e.tenant}
	switch tipo {
	case "tarefa":
		p.TarefaID = interno
	case "lista":
		p.ListaID = interno
	default:
		p.PastaID = interno
	}
	clientes, err := q.ClientesDoLugarImportado(ctx, p)
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("cliente do pai do Doc: %w", err)
	}
	if len(clientes) != 1 {
		return pgtype.UUID{}, nil
	}
	autorizado, err := e.pasta.Autorizado(ctx, e.tenant, clientes[0])
	if err != nil || !autorizado {
		return pgtype.UUID{}, err
	}
	return clientes[0], nil
}

// nomeDaPaginaDoc é o nome original "<Doc> · <página>.md", sem barra (que o nome de anexo cortaria).
func nomeDaPaginaDoc(doc, pagina string) string {
	nome := strings.ReplaceAll(strings.TrimSpace(doc)+" · "+strings.TrimSpace(pagina), "/", "-")
	return nomeDoAnexo(strings.TrimSuffix(nome, ".md") + ".md")
}
