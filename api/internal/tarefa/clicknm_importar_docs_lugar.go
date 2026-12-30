package tarefa

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// O lugar do Doc decide se ele entra (specs 100, parte B, e 102, cenários 2, 6 e 9). A API do ClickUp não diz se o Doc em si
// é privado (docs/referencia/clickup/privacidade.md), então confere-se tudo que está acima dele, antes de ler as páginas.

// paisDeDoc é o tipo do pai no mapa e na pergunta de privacidade (vazio = espaço, que não tem /acls); os outros pais (7 e
// 12) são o Doc solto no workspace.
var paisDeDoc = map[clickup.TipoDoPai]struct{ mapa, privacidade string }{
	clickup.PaiTarefa: {tipoMapaTarefa, clickup.TipoTarefa},
	clickup.PaiLista:  {tipoMapaLista, clickup.TipoLista},
	clickup.PaiPasta:  {tipoMapaPasta, clickup.TipoPasta},
	clickup.PaiEspaco: {tipoMapaEspaco, ""},
}

// docEntra diz se o Doc entra e o cliente da pasta dele (vazio = nenhum). O que fica de fora sai daqui contado ou
// bloqueado, sem o nome; o de espaço que não foi escolhido, nem isso.
func (e *execucao) docEntra(ctx context.Context, d clickup.Doc) (cliente pgtype.UUID, entra bool, err error) {
	if _, temLugar := paisDeDoc[d.Pai.Tipo]; !temLugar {
		if len(e.espacoIDs) == 0 { // não há como saber se é privado: conta e fica pendente, com o link
			e.relatorio.somarDocSemCliente()
			e.bloquear(tipoMapaDoc, string(d.ID), motivoNaoVerificado, lugarClickUp{}, 0)
		}
		return pgtype.UUID{}, false, nil
	}
	onde, err := e.lugarDoPai(ctx, d.Pai)
	if err != nil {
		return pgtype.UUID{}, false, err
	}
	if len(e.espacoIDs) > 0 && onde.Espaco != "" && !slices.Contains(e.espacoIDs, onde.Espaco) {
		return pgtype.UUID{}, false, nil
	}
	motivo, err := e.motivoDoPai(ctx, d.Pai, onde)
	if err != nil {
		return pgtype.UUID{}, false, err
	}
	if motivo == "" {
		return e.docNoNM(ctx, d, onde.Espaco)
	}
	if motivo, err = e.motivoComMapa(ctx, tipoMapaDoc, string(d.ID), motivo); err != nil {
		return pgtype.UUID{}, false, err
	}
	e.bloquear(tipoMapaDoc, string(d.ID), motivo, onde, 0)
	return pgtype.UUID{}, false, nil
}

// lugarDoPai é onde o pai do Doc está no ClickUp; sem Espaco, o ClickUp não disse. A privacidade é perguntada antes: ela
// responde 404 ao que o token não alcança, e um 401 no GET do item pararia a importação como token recusado.
func (e *execucao) lugarDoPai(ctx context.Context, pai clickup.PaiDoDoc) (lugarClickUp, error) {
	id, tipo := string(pai.ID), paisDeDoc[pai.Tipo].privacidade
	if tipo == "" {
		return lugarClickUp{Espaco: id}, nil
	}
	if l := e.lugarDaLista(id); pai.Tipo == clickup.PaiLista && l.Espaco != "" {
		return l, nil
	}
	if m, err := e.motivoDoItem(ctx, tipo, id); err != nil || m == motivoNaoVerificado {
		return lugarClickUp{}, err
	}
	if pai.Tipo == clickup.PaiTarefa {
		l, err := e.lugarDa(ctx, id)
		return l.onde, err
	}
	if l, ok := e.conferido.pais[tipo+"/"+id]; ok {
		return l, nil
	}
	r, err := e.cliente.Lugar(ctx, tipo, id)
	if _, recusa := errors.AsType[*clickup.ErrResposta](err); err != nil && !recusa {
		return lugarClickUp{}, fmt.Errorf("lugar do Doc: %w", err)
	}
	l := lugarClickUp{Pasta: id, Espaco: string(r.Espaco.ID)}
	if pai.Tipo == clickup.PaiLista {
		l.Lista, l.Pasta = id, ""
		if !r.Pasta.Oculta {
			l.Pasta = string(r.Pasta.ID)
		}
	}
	if e.conferido.pais == nil {
		e.conferido.pais = map[string]lugarClickUp{}
	}
	e.conferido.pais[tipo+"/"+id] = l
	return l, nil
}

// motivoDoPai diz por que o pai do Doc, ou algo acima dele, não pode entrar; sem resposta clara, não entra.
func (e *execucao) motivoDoPai(ctx context.Context, pai clickup.PaiDoDoc, onde lugarClickUp) (string, error) {
	if onde.Espaco == "" {
		return motivoNaoVerificado, nil
	}
	if m, err := e.motivoDoLugar(ctx, onde); err != nil || m != "" {
		return m, err
	}
	// a pasta que não vem entre as do espaço pode estar dentro de uma privada
	if onde.Pasta != "" && !slices.ContainsFunc(e.conferido.pastas[onde.Espaco], func(p clickup.Pasta) bool { return string(p.ID) == onde.Pasta }) {
		return motivoNaoVerificado, nil
	}
	if pai.Tipo != clickup.PaiTarefa {
		return "", nil
	}
	_, m, err := e.motivoDaTarefa(ctx, string(pai.ID))
	return m, err
}

// docNoNM confere o lugar no NM: o que não está nele é falha; o de espaço fechado fica retido, porque a pasta do cliente e
// a memória do Caco são de toda a equipe. O pai pode ter ficado no espaço de antes: vale também o de agora no ClickUp
// (cenário 26). O cliente é o do pai, quando é um só e autorizado.
func (e *execucao) docNoNM(ctx context.Context, d clickup.Doc, espaco string) (cliente pgtype.UUID, entra bool, err error) {
	q := db.New(e.banco)
	tipo, pai := paisDeDoc[d.Pai.Tipo].mapa, string(d.Pai.ID)
	ja, err := e.doMapa(ctx, q, tipo, []string{pai})
	if err != nil {
		return pgtype.UUID{}, false, err
	}
	agora, err := e.doMapa(ctx, q, tipoMapaEspaco, []string{espaco})
	if err != nil {
		return pgtype.UUID{}, false, err
	}
	refs, err := q.AcessoDasRefs(ctx, db.AcessoDasRefsParams{TenantID: e.tenant, Ids: []pgtype.UUID{ja[pai], agora[espaco]}})
	tem := func(id pgtype.UUID) bool {
		return slices.ContainsFunc(refs, func(r db.AcessoDasRefsRow) bool { return r.ID == id })
	}
	switch {
	case err != nil:
		return pgtype.UUID{}, false, fmt.Errorf("espaço do pai do Doc: %w", err)
	case !tem(ja[pai]) || !tem(agora[espaco]):
		e.relatorio.falhou(falhaImportacao{Tipo: tipoMapaDoc, IDExterno: string(d.ID), Motivo: "o lugar do Doc no ClickUp não foi importado"})
		return pgtype.UUID{}, false, nil
	case slices.ContainsFunc(refs, func(r db.AcessoDasRefsRow) bool { return r.EspacoPrivado }):
		e.relatorio.somarDocsRetidos(1)
		return pgtype.UUID{}, false, nil
	case e.pasta == nil || tipo == tipoMapaEspaco:
		return pgtype.UUID{}, true, nil
	}
	cliente, err = e.clienteDoLugar(ctx, q, tipo, ja[pai])
	return cliente, err == nil, err
}

// clienteDoLugar é o cliente das tarefas do lugar, quando é um só e autorizado.
func (e *execucao) clienteDoLugar(ctx context.Context, q *db.Queries, tipo string, interno pgtype.UUID) (pgtype.UUID, error) {
	clientes, err := clientesDoLugar(ctx, q, db.ClientesDoLugarImportadoParams{TenantID: e.tenant}, tipo, interno)
	if err != nil || len(clientes) != 1 {
		return pgtype.UUID{}, err
	}
	autorizado, err := e.pasta.Autorizado(ctx, e.tenant, clientes[0])
	if err != nil || !autorizado {
		return pgtype.UUID{}, err
	}
	return clientes[0], nil
}

func clientesDoLugar(ctx context.Context, q *db.Queries, p db.ClientesDoLugarImportadoParams, tipo string, interno pgtype.UUID) ([]pgtype.UUID, error) {
	switch tipo {
	case tipoMapaTarefa:
		p.TarefaID = interno
	case tipoMapaLista:
		p.ListaID = interno
	case tipoMapaPasta:
		p.PastaID = interno
	default:
		p.EspacoID = interno
	}
	clientes, err := q.ClientesDoLugarImportado(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("clientes do lugar do Doc: %w", err)
	}
	return clientes, nil
}

// docTravado diz se o Doc fica fora da memória do Caco, até como material interno, porque o lugar dele tem tarefa de cliente
// com o processamento travado, ligada ou não, ou porque ele mesmo cita um (spec 102, cenário 25). A subtarefa não herda o
// cliente travado, então as de cima contam.
func docTravado(ctx context.Context, e *execucao, d clickup.Doc, paginas []clickup.PaginaDoc) (bool, error) {
	if !e.indexar || e.pasta == nil {
		return false, nil
	}
	q, tipo, pai := db.New(e.banco), paisDeDoc[d.Pai.Tipo].mapa, string(d.Pai.ID)
	ja, err := e.doMapa(ctx, q, tipo, []string{pai})
	if err != nil {
		return false, err
	}
	clientes, err := clientesDoLugar(ctx, q, db.ClientesDoLugarImportadoParams{TenantID: e.tenant, AsDeCima: true, Travadas: e.travadas}, tipo, ja[pai])
	if err != nil {
		return false, err
	}
	for _, c := range clientes {
		if !c.Valid {
			return true, nil
		}
		if ok, err := e.pasta.Autorizado(ctx, e.tenant, c); err != nil || !ok {
			return true, err
		}
	}
	return citaTravado(ctx, e, d, paginas)
}

// citaTravado diz se o título do Doc, uma página dele ou o nome do lugar (a lista, a pasta e o espaço dele) aponta cliente com o
// processamento travado, como a vinculos vê na tarefa.
func citaTravado(ctx context.Context, e *execucao, d clickup.Doc, paginas []clickup.PaginaDoc) (bool, error) {
	onde, err := e.lugarDoPai(ctx, d.Pai) // o docEntra já perguntou ao ClickUp
	if err != nil {
		return true, err
	}
	citam := []CandidatoPasta{{NomeTarefa: d.Nome}}
	for _, l := range [][2]string{{tipoMapaEspaco, onde.Espaco}, {tipoMapaPasta, onde.Pasta}, {tipoMapaLista, onde.Lista}} {
		nomes, err := db.New(e.banco).NomesImportados(ctx, db.NomesImportadosParams{TenantID: e.tenant, Fonte: FonteClickUp, Tipo: l[0], IdsExternos: l[1:],
			EspacoExterno: onde.Espaco})
		if err != nil {
			return true, fmt.Errorf("nome do lugar do Doc: %w", err)
		}
		for _, n := range nomes {
			citam = append(citam, CandidatoPasta{NomeLista: n.Nome})
		}
	}
	for _, p := range paginas {
		citam = append(citam, CandidatoPasta{NomeTarefa: p.Nome, Textos: []string{p.Conteudo}})
	}
	for _, c := range citam {
		id, err := e.pasta.Identificar(ctx, e.tenant, c)
		if err != nil {
			return true, fmt.Errorf("identificar cliente do Doc: %w", err)
		}
		if id.Travado {
			return true, nil
		}
	}
	return false, nil
}
