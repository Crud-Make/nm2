package tarefa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// paginaConsulta são as tarefas da resposta (a mesma tarefa pode estar em vários grupos) e os ids sem repetir: cada
// parte (responsáveis, tags, contagens, campos) é uma consulta só para a página inteira, sem N+1.
type paginaConsulta struct {
	ts    []ItemDaConsulta
	porID map[pgtype.UUID][]int
	ids   []pgtype.UUID
}

func novaPagina(ts []ItemDaConsulta) *paginaConsulta {
	p := &paginaConsulta{ts: ts, porID: map[pgtype.UUID][]int{}}
	for i := range ts {
		id := mustUUID(ts[i].ID)
		if _, ok := p.porID[id]; !ok {
			p.ids = append(p.ids, id)
		}
		p.porID[id] = append(p.porID[id], i)
	}
	return p
}

// cada aplica f em todas as linhas da tarefa.
func (p *paginaConsulta) cada(id pgtype.UUID, f func(t *ItemDaConsulta)) {
	for _, i := range p.porID[id] {
		f(&p.ts[i])
	}
}

// completar preenche responsáveis (o primeiro é o responsável), tags, contagens e os campos pedidos.
func (p *paginaConsulta) completar(ctx context.Context, b Banco, quem sessao.Identidade, pedidos []pgtype.UUID) error {
	if len(p.ids) == 0 {
		return nil
	}
	q := db.New(b)
	rs, err := q.ResponsaveisDasTarefas(ctx, db.ResponsaveisDasTarefasParams{TenantID: quem.TenantID, TarefaIds: p.ids})
	if err != nil {
		return fmt.Errorf("responsáveis da consulta: %w", err)
	}
	for _, r := range rs {
		p.cada(r.TarefaID, func(t *ItemDaConsulta) {
			t.Responsaveis = append(t.Responsaveis, Responsavel{r.UsuarioID.String(), r.Nome})
			t.Responsavel = &t.Responsaveis[0]
		})
	}
	tags, err := q.TagsDasTarefas(ctx, db.TagsDasTarefasParams{TenantID: quem.TenantID, TarefaIds: p.ids})
	if err != nil {
		return fmt.Errorf("tags da consulta: %w", err)
	}
	for _, g := range tags {
		p.cada(g.TarefaID, func(t *ItemDaConsulta) {
			t.Tags = append(t.Tags, TagTarefa{ID: g.ID.String(), Nome: g.Nome, Cor: g.Cor})
		})
	}
	if err := p.contar(ctx, q, quem); err != nil {
		return err
	}
	return p.completarCampos(ctx, b, quem, pedidos)
}

func (p *paginaConsulta) contar(ctx context.Context, q *db.Queries, quem sessao.Identidade) error {
	subs, err := q.ContarSubtarefas(ctx, db.ContarSubtarefasParams{TenantID: quem.TenantID, TarefaIds: p.ids,
		VePrivado: PodeVerPrivado(quem.Papel), UsuarioID: quem.UsuarioID})
	if err != nil {
		return fmt.Errorf("subtarefas da consulta: %w", err)
	}
	for _, s := range subs {
		p.cada(s.TarefaPaiID, func(t *ItemDaConsulta) { t.Subtarefas = ContagemSubtarefas{s.Total, s.Fechadas} })
	}
	cks, err := q.ContarChecklist(ctx, db.ContarChecklistParams{TenantID: quem.TenantID, TarefaIds: p.ids})
	if err != nil {
		return fmt.Errorf("checklist da consulta: %w", err)
	}
	for _, c := range cks {
		p.cada(c.TarefaID, func(t *ItemDaConsulta) { t.Checklist = ContagemChecklist{c.Total, c.Feitos} })
	}
	return nil
}
