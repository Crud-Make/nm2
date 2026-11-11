package tarefa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// EventoAtualizada sai em toda escrita que mudou campo da tarefa: o id nos dados e os nomes dos campos no Extra, que
// não vai para a tabela de eventos (só id e enum lá, cenário 2) (spec 055-B).
var EventoAtualizada = eventos.Declarar("tarefa.atualizada.v1")

// travarLinha trava a tarefa até o fim da transação: é o "antes" do histórico.
func travarLinha(ctx context.Context, tx pgx.Tx, tenant, id pgtype.UUID) (db.Tarefa, error) {
	t, err := db.New(tx).TravarTarefa(ctx, db.TravarTarefaParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return t, ErrNaoEncontrada
	}
	if err != nil {
		return t, fmt.Errorf("travar tarefa: %w", err)
	}
	return t, nil
}

// registrarEscrita relê a linha, grava uma linha de histórico por campo mudado (mais as listas dadas em extras) e
// publica tarefa.atualizada.v1, tudo na transação de quem escreveu (spec 055, item 17).
func registrarEscrita(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, antes db.Tarefa, extras ...Mudanca) error {
	depois, err := travarLinha(ctx, tx, quem.TenantID, antes.ID)
	if err != nil {
		return err
	}
	ms := append(mudancasDaLinha(antes, depois), extras...)
	campos, err := camposMudados(ms)
	if err != nil || len(campos) == 0 {
		return err
	}
	if err := gravarHistorico(ctx, tx, quem.TenantID, antes.ID, quem.UsuarioID, fonteDe(ctx, quem), ms...); err != nil {
		return err
	}
	id := antes.ID.String()
	ev := eventos.Evento{Nome: EventoAtualizada, Chave: id + "|atualizada|" + time.Now().UTC().Format(time.RFC3339Nano),
		Dados: dadosDoFato(antes.ID, fonteDe(ctx, quem)), Extra: campos}
	if err := eventos.Publicar(ctx, tx, quem.TenantID, ev); err != nil {
		return fmt.Errorf("publicar tarefa atualizada: %w", err)
	}
	return nil
}

// mudancasDaLinha compara as colunas que a pessoa vê, com o nome do contrato; as iguais o gravarHistorico pula.
func mudancasDaLinha(a, d db.Tarefa) []Mudanca {
	return []Mudanca{
		{"descricao", a.Descricao, d.Descricao}, {"prioridade", a.Prioridade, d.Prioridade},
		{"prazo", a.Prazo, d.Prazo}, {"status", a.Status, d.Status}, {"statusId", a.StatusID, d.StatusID},
		{"listaId", a.ListaID, d.ListaID}, {"precisaAjuda", a.PrecisaAjuda, d.PrecisaAjuda},
		{"tarefaPaiId", a.TarefaPaiID, d.TarefaPaiID}, {"tipo", a.Tipo, d.Tipo}, {"tipoId", a.TipoID, d.TipoID},
		{"inicio", a.Inicio, d.Inicio}, {"duracaoMin", a.DuracaoMin, d.DuracaoMin}, {"contatoId", a.ContatoID, d.ContatoID},
		{"linkReuniao", a.LinkReuniao, d.LinkReuniao}, {"descricaoRica", bruto(a.DescricaoRica), bruto(d.DescricaoRica)},
		{"prazoComHora", a.PrazoComHora, d.PrazoComHora}, {"estimativaMin", a.EstimativaMin, d.EstimativaMin},
		{"pontos", a.Pontos, d.Pontos}, {"recorrencia", bruto(a.Recorrencia), bruto(d.Recorrencia)},
		{"arquivadaEm", a.ArquivadaEm, d.ArquivadaEm},
	}
}

// bruto passa o jsonb como está; vazio vira nulo.
func bruto(b []byte) any {
	if len(b) == 0 {
		return nil
	}
	return json.RawMessage(b)
}

// camposMudados são os nomes das mudanças com diferença, sem repetir.
func camposMudados(ms []Mudanca) ([]string, error) {
	var campos []string
	for _, m := range ms {
		diferente, err := m.diferente()
		if err != nil {
			return nil, err
		}
		if diferente {
			campos = append(campos, m.Campo)
		}
	}
	return campos, nil
}

// listasDaTarefa são os ids de responsáveis, observadores e tags, para o antes e o depois do histórico.
func listasDaTarefa(ctx context.Context, q *db.Queries, tenant, id pgtype.UUID) (resp, obs, tags []string, err error) {
	ids := []pgtype.UUID{id}
	rs, err := q.ResponsaveisDasTarefas(ctx, db.ResponsaveisDasTarefasParams{TenantID: tenant, TarefaIds: ids})
	if err != nil {
		return nil, nil, nil, fmt.Errorf("responsáveis da tarefa: %w", err)
	}
	os, err := q.ObservadoresDasTarefas(ctx, db.ObservadoresDasTarefasParams{TenantID: tenant, TarefaIds: ids})
	if err != nil {
		return nil, nil, nil, fmt.Errorf("observadores da tarefa: %w", err)
	}
	gs, err := q.TagsDasTarefas(ctx, db.TagsDasTarefasParams{TenantID: tenant, TarefaIds: ids})
	if err != nil {
		return nil, nil, nil, fmt.Errorf("tags da tarefa: %w", err)
	}
	for _, r := range rs {
		resp = append(resp, r.UsuarioID.String())
	}
	for _, o := range os {
		obs = append(obs, o.UsuarioID.String())
	}
	for _, g := range gs {
		tags = append(tags, g.ID.String())
	}
	return resp, obs, tags, nil
}
