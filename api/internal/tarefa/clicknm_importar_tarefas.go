package tarefa

import (
	"cmp"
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

// Fase "tarefas" (spec 055-K): cada chamada importa uma página de 100 tarefas e subtarefas de uma lista, com
// descrição, status, pessoas, tags, datas, tipo, valores e checklists; a origem é importacao, sem recorrência nem
// obrigatório, e o histórico tem fonte sistema.

const motivoImportada = "Importada do ClickUp"

// importarTarefas é o rodar da fase de tarefas.
func importarTarefas(ctx context.Context, e *execucao) (bool, error) {
	p, fim, err := e.proximaPagina(ctx)
	if err != nil || fim {
		return fim, err
	}
	tipos, err := e.tiposNovos(ctx, p.tarefas)
	if err != nil {
		return false, err
	}
	if _, err := e.conferirConflitos(ctx, p.tarefas); err != nil {
		return false, err
	}
	e.somarTotal("tarefa", len(p.tarefas))
	p.proximo.Desde = e.desdeDoTempo(p)
	return false, gravarComHistorico(ctx, e, p, func(tx pgx.Tx) error {
		if slices.ContainsFunc(p.tarefas, func(t clickup.Tarefa) bool { return t.Pai != "" }) {
			if err := travarArvore(ctx, db.New(tx), e.tenant); err != nil { // antes de qualquer linha
				return err
			}
		}
		if err := e.gravarTipos(ctx, tx, tipos); err != nil {
			return err
		}
		l, err := e.carregarLote(ctx, tx, p)
		if err != nil {
			return err
		}
		for _, t := range p.tarefas {
			f := falhaImportacao{Tipo: "tarefa", IDExterno: t.ID, Nome: t.Nome, Motivo: "a tarefa não pôde ser gravada"}
			if err := e.porItem(ctx, tx, f, func(tx pgx.Tx) error { return l.gravarTarefa(ctx, tx, t) }); err != nil {
				return err
			}
		}
		if err := db.New(tx).MarcarTarefasLidas(ctx, db.MarcarTarefasLidasParams{ImportacaoID: e.id, TenantID: e.tenant,
			Fonte: FonteClickUp, IdsExternos: idsExternos(p.tarefas)}); err != nil {
			return fmt.Errorf("marcar tarefas lidas: %w", err)
		}
		return nil
	})
}

// tiposNovos lê do ClickUp, fora da transação, os custom items da página que ainda não estão no mapa.
func (e *execucao) tiposNovos(ctx context.Context, ts []clickup.Tarefa) ([]clickup.TipoDeTarefa, error) {
	var externos []string
	for _, t := range ts {
		if id := tipoExterno(t); id != "" {
			externos = append(externos, id)
		}
	}
	if len(externos) == 0 {
		return nil, nil
	}
	m, err := e.doMapa(ctx, db.New(e.banco), "tipo_tarefa", externos)
	if err != nil || len(m) == len(unicosTexto(externos)) {
		return nil, err
	}
	todos, err := e.cliente.TiposDeTarefa(ctx, e.workspaceID)
	if err != nil {
		return nil, fmt.Errorf("tipos de tarefa: %w", err)
	}
	var novos []clickup.TipoDeTarefa
	for _, t := range todos {
		if _, ok := m[string(t.ID)]; !ok && contemTexto(externos, string(t.ID)) {
			novos = append(novos, t)
		}
	}
	return novos, nil
}

// gravarTipos cria o tipo do escritório de cada custom item, até 20; o excedente vai para o relatório.
func (e *execucao) gravarTipos(ctx context.Context, tx pgx.Tx, tipos []clickup.TipoDeTarefa) error {
	q := db.New(tx)
	for _, t := range tipos {
		nome, _ := CortarRunas(strings.TrimSpace(t.Nome), 40)
		r, err := q.ImportarTipoTarefa(ctx, db.ImportarTipoTarefaParams{TenantID: e.tenant, Nome: nome, Limite: maxTipos,
			Fonte: FonteClickUp, IDExterno: string(t.ID), ImportacaoID: e.id})
		if errors.Is(err, pgx.ErrNoRows) {
			e.relatorio.falhou(falhaImportacao{Tipo: "tipo_tarefa", IDExterno: string(t.ID), Nome: nome, Motivo: tituloTetoTipos})
			continue
		}
		if err != nil {
			return fmt.Errorf("importar tipo de tarefa: %w", err)
		}
		e.contar("tipo_tarefa", r.Criado)
	}
	return nil
}

// gravarTarefa grava a linha, as pessoas e tags, os valores e os checklists, e o histórico com fonte sistema; a que já
// está no mapa só é gravada se mudou no ClickUp e não no NM (spec 102, cenário 10).
func (l *loteTarefas) gravarTarefa(ctx context.Context, tx pgx.Tx, t clickup.Tarefa) error {
	q := db.New(tx)
	antes, err := l.antes(ctx, tx, t.ID)
	if err != nil {
		return err
	}
	lados, err := ladosDasTarefas(ctx, q, l.e.tenant, t.ID)
	if err != nil {
		return err
	}
	lado, ja := lados[t.ID]
	if _, cortada := descricaoDoMarkdown(t.DescricaoMarkdown); cortada && (!ja || lado.viva) { // aponta mesmo sem mudança (cenário 17)
		l.e.relerInteira(l.e.conferido.tarefas[t.ID].onde.Lista)
		l.e.relatorio.falhou(falhaImportacao{Tipo: "descricao", IDExterno: t.ID, Nome: t.Nome, Motivo: "descrição cortada no limite da descrição em blocos"})
	}
	if ja {
		if segue, err := l.e.seguirGravando(ctx, tx, t, lado); err != nil || !segue {
			return err
		}
	}
	return l.escreverTarefa(ctx, tx, t, antes)
}

// escreverTarefa grava a tarefa decidida por gravarTarefa e a base dos dois lados.
func (l *loteTarefas) escreverTarefa(ctx context.Context, tx pgx.Tx, t clickup.Tarefa, antes db.Tarefa) error {
	q := db.New(tx)
	resp0, obs0, tags0, err := listasDaTarefa(ctx, q, l.e.tenant, antes.ID)
	if err != nil {
		return err
	}
	p, err := l.linha(ctx, q, t, antes)
	if err != nil {
		return err
	}
	r, err := q.ImportarTarefa(ctx, p)
	if err != nil {
		return fmt.Errorf("importar tarefa: %w", vinculoDaFK(err))
	}
	l.tarefas[t.ID] = r.ID
	if err := l.completar(ctx, tx, r.ID, t); err != nil {
		return err
	}
	depois, err := travarLinha(ctx, tx, l.e.tenant, r.ID)
	if err != nil {
		return err
	}
	resp, obs, tags, err := listasDaTarefa(ctx, q, l.e.tenant, r.ID)
	if err != nil {
		return err
	}
	ms := append(mudancasDaLinha(semCredencial(l.e.cliente, antes), depois), Mudanca{"responsaveis", resp0, resp}, Mudanca{"observadores", obs0, obs}, Mudanca{"tags", tags0, tags})
	if err := GravarHistorico(ctx, tx, l.e.tenant, r.ID, pgtype.UUID{}, FonteSistema, ms...); err != nil {
		return err
	}
	l.e.contar("tarefa", r.Criado)
	return l.e.baseDaGravada(ctx, q, t, l.pendentes(t, p.TarefaPaiID))
}

// completar grava as pessoas e tags, os valores dos campos e os checklists da tarefa já gravada.
func (l *loteTarefas) completar(ctx context.Context, tx pgx.Tx, id pgtype.UUID, t clickup.Tarefa) error {
	ls := Listas{ResponsavelIDs: l.pessoas(t.Responsaveis), ObservadorIDs: l.pessoas(t.Observadores), TagIDs: l.tagsDe(t.Tags)}
	if err := aplicarListas(ctx, tx, l.e.tenant, id, ls); err != nil {
		return err
	}
	if err := l.gravarValores(ctx, tx, id, t); err != nil {
		return err
	}
	return l.gravarChecklists(ctx, tx, id, t.Checklists)
}

// antes trava a tarefa já importada, para ninguém editar entre a comparação e a gravação (é o "antes" do histórico); a
// nova e a apagada no NM voltam vazias.
func (l *loteTarefas) antes(ctx context.Context, tx pgx.Tx, externo string) (db.Tarefa, error) {
	id, ok := l.mapeadas[externo]
	if !ok {
		return db.Tarefa{}, nil
	}
	t, err := travarLinha(ctx, tx, l.e.tenant, id)
	if errors.Is(err, ErrNaoEncontrada) {
		return db.Tarefa{}, nil
	}
	return t, err
}

// linha monta a tarefa: status pelo mapa (ou o primeiro do grupo na lista), pai, tipo e datas.
func (l *loteTarefas) linha(ctx context.Context, q *db.Queries, t clickup.Tarefa, antes db.Tarefa) (db.ImportarTarefaParams, error) {
	status, ok := l.status[t.Status.ID]
	if _, emVigor := l.grupos[status]; !ok || !emVigor {
		status = l.primeiro[grupoDoTipoClickUp[t.Status.Tipo]]
	}
	if !status.Valid {
		return db.ImportarTarefaParams{}, Regra422("Status do ClickUp sem par na lista")
	}
	ordem, err := noFim(q.UltimaOrdemTarefa(ctx, db.UltimaOrdemTarefaParams{TenantID: l.e.tenant, ListaID: l.lista, StatusID: status}))
	if err != nil {
		return db.ImportarTarefaParams{}, err
	}
	var rica []byte
	if d, _ := descricaoDoMarkdown(t.DescricaoMarkdown); d != nil {
		rica, _ = d.Valida()
	}
	pai, err := l.paiDe(ctx, q, t, antes)
	if err != nil {
		return db.ImportarTarefaParams{}, err
	}
	inicio, prazo := datasDoClickUp(t)
	resp := l.pessoas(t.Responsaveis)
	return db.ImportarTarefaParams{TenantID: l.e.tenant, Descricao: nomeDaTarefa(t.Nome), IDExterno: t.ID, Motivo: motivoImportada,
		CriadaPor: l.e.equipe[emailChave(t.Criador.Email)], ListaID: l.lista, StatusID: status, Status: statusDoGrupo[l.grupos[status]],
		ConcluidaEm: horaDoClickUp(cmp.Or(t.Fechada, t.Feita)), Prioridade: prioridadeDoClickUp(t.Prioridade), ResponsavelID: primeiroDe(resp),
		Inicio: inicio, Prazo: prazo, PrazoComHora: prazoComHoraDoClickUp(t), EstimativaMin: estimativaDoClickUp(t.EstimativaMs),
		Pontos: pontosDoClickUp(t.Pontos), TipoID: l.tipos[tipoExterno(t)], TarefaPaiID: pai, DescricaoRica: rica,
		Ordem: ordem, CriadaEm: horaDoClickUp(&t.Criada), Fonte: FonteClickUp, ImportacaoID: l.e.id}, nil
}

// tagsDe casa as tags da tarefa pelo nome no espaço; a que não existe fica de fora.
func (l *loteTarefas) tagsDe(ts []clickup.Tag) []pgtype.UUID {
	ids := []pgtype.UUID{}
	for _, t := range ts {
		if id, ok := l.tags[strings.ToLower(t.Nome)]; ok && !contem(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids
}

func unicosTexto(ss []string) map[string]bool {
	m := map[string]bool{}
	for _, s := range ss {
		m[s] = true
	}
	return m
}

func contemTexto(ss []string, s string) bool {
	return unicosTexto(ss)[s]
}
