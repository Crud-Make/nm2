package tarefa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// TagTarefa é o schema TagTarefa: a tag é do espaço.
type TagTarefa struct {
	ID       string `json:"id"`
	EspacoID string `json:"espacoId,omitempty"`
	Nome     string `json:"nome"`
	Cor      string `json:"cor"`
}

// ContagemSubtarefas são as filhas diretas (total e fechadas).
type ContagemSubtarefas struct {
	Total    int64 `json:"total"`
	Fechadas int64 `json:"fechadas"`
}

// ContagemChecklist são os itens de todos os checklists (total e feitos).
type ContagemChecklist struct {
	Total  int64 `json:"total"`
	Feitos int64 `json:"feitos"`
}

// completar preenche responsáveis, observadores, tags e as contagens das tarefas, com uma consulta por parte.
func completar(ctx context.Context, b Banco, quem sessao.Identidade, ts []Tarefa) error {
	if len(ts) == 0 {
		return nil
	}
	ids, pos := make([]pgtype.UUID, len(ts)), map[string]int{}
	for i := range ts {
		_ = ids[i].Scan(ts[i].ID) // o id veio do banco
		pos[ts[i].ID] = i
		ts[i].Responsaveis, ts[i].Observadores, ts[i].Tags = []Responsavel{}, []Responsavel{}, []TagTarefa{}
	}
	q, tenant := db.New(b), quem.TenantID
	if err := completarPessoas(ctx, q, tenant, ids, pos, ts); err != nil {
		return err
	}
	tags, err := q.TagsDasTarefas(ctx, db.TagsDasTarefasParams{TenantID: tenant, TarefaIds: ids})
	if err != nil {
		return fmt.Errorf("tags das tarefas: %w", err)
	}
	for _, g := range tags {
		t := &ts[pos[g.TarefaID.String()]]
		t.Tags = append(t.Tags, TagTarefa{ID: g.ID.String(), Nome: g.Nome, Cor: g.Cor})
	}
	return completarContagens(ctx, q, quem, ids, pos, ts)
}

func completarPessoas(ctx context.Context, q *db.Queries, tenant pgtype.UUID, ids []pgtype.UUID, pos map[string]int, ts []Tarefa) error {
	rs, err := q.ResponsaveisDasTarefas(ctx, db.ResponsaveisDasTarefasParams{TenantID: tenant, TarefaIds: ids})
	if err != nil {
		return fmt.Errorf("responsáveis das tarefas: %w", err)
	}
	for _, r := range rs {
		t := &ts[pos[r.TarefaID.String()]]
		t.Responsaveis = append(t.Responsaveis, Responsavel{r.UsuarioID.String(), r.Nome})
	}
	os, err := q.ObservadoresDasTarefas(ctx, db.ObservadoresDasTarefasParams{TenantID: tenant, TarefaIds: ids})
	if err != nil {
		return fmt.Errorf("observadores das tarefas: %w", err)
	}
	for _, o := range os {
		t := &ts[pos[o.TarefaID.String()]]
		t.Observadores = append(t.Observadores, Responsavel{o.UsuarioID.String(), o.Nome})
	}
	return nil
}

func completarContagens(ctx context.Context, q *db.Queries, quem sessao.Identidade, ids []pgtype.UUID, pos map[string]int, ts []Tarefa) error {
	subs, err := q.ContarSubtarefas(ctx, db.ContarSubtarefasParams{TenantID: quem.TenantID, TarefaIds: ids,
		VePrivado: PodeVerPrivado(quem.Papel), UsuarioID: quem.UsuarioID})
	if err != nil {
		return fmt.Errorf("contar subtarefas: %w", err)
	}
	for _, s := range subs {
		ts[pos[s.TarefaPaiID.String()]].Subtarefas = ContagemSubtarefas{s.Total, s.Fechadas}
	}
	cks, err := q.ContarChecklist(ctx, db.ContarChecklistParams{TenantID: quem.TenantID, TarefaIds: ids})
	if err != nil {
		return fmt.Errorf("contar checklist: %w", err)
	}
	for _, c := range cks {
		ts[pos[c.TarefaID.String()]].Checklist = ContagemChecklist{c.Total, c.Feitos}
	}
	return nil
}
