package tarefa

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Acréscimos da 055-D2 na consulta: o período do Calendário e do Gantt e as dependências (bloqueadaPor).

// maxPeriodoConsulta é o teto de tarefas da resposta com periodo (um grupo só).
const maxPeriodoConsulta = 500

// PeriodoConsulta é o período {de, ate} (datas no fuso de São Paulo).
type PeriodoConsulta struct {
	De  string `json:"de"`
	Ate string `json:"ate"`
}

// periodoDatas é o período já conferido.
type periodoDatas struct{ de, ate pgtype.Date }

// lerPeriodo confere as datas (AAAA-MM-DD) e que de não passa de ate (422 com o caminho).
func lerPeriodo(p *PeriodoConsulta) (*periodoDatas, error) {
	if p == nil {
		return nil, nil
	}
	de, err := time.Parse(time.DateOnly, p.De)
	if err != nil {
		return nil, erroConfig("periodo.de", "Data inválida")
	}
	ate, err := time.Parse(time.DateOnly, p.Ate)
	if err != nil {
		return nil, erroConfig("periodo.ate", "Data inválida")
	}
	if ate.Before(de) {
		return nil, erroConfig("periodo.ate", "O fim do período vem antes do começo")
	}
	if ate.After(de.AddDate(3, 0, 0)) {
		return nil, erroConfig("periodo.ate", "O período passa de 3 anos; escolha um intervalo menor")
	}
	return &periodoDatas{de: pgtype.Date{Time: de, Valid: true}, ate: pgtype.Date{Time: ate, Valid: true}}, nil
}

// diaNoFuso é o dia da data no fuso de São Paulo.
func diaNoFuso(col string) string { return "(" + col + " AT TIME ZONE '" + fusoClickNM + "')::date" }

// periodo é o trecho do intervalo início–prazo que toca o período; com uma data só, ela vale pelas duas pontas e,
// sem nenhuma, o COALESCE dá nulo e a tarefa fica fora.
func (m *montador) periodo(p *periodoDatas) string {
	ini, fim := diaNoFuso("t.inicio"), diaNoFuso("t.prazo")
	return " AND COALESCE(" + ini + ", " + fim + ") <= " + m.param(p.ate) + "::date AND COALESCE(" + fim + ", " + ini +
		") >= " + m.param(p.de) + "::date"
}

// consultaBloqueios são as dependências das tarefas da página cuja tarefa esperada a pessoa vê (mesma base fixa).
func (m *montador) consultaBloqueios(ids []pgtype.UUID) string {
	return `SELECT d.tarefa_id, d.espera_por_id FROM tarefas_dependencias d
JOIN tarefas b ON b.tenant_id = d.tenant_id AND b.id = d.espera_por_id
WHERE d.tenant_id = $1 AND d.tarefa_id = ANY(` + m.param(ids) + `::uuid[]) AND ` + m.base("b", true) + `
ORDER BY d.tarefa_id, d.criado_em, d.espera_por_id`
}

// bloqueios preenche bloqueadaPor em todas as tarefas da página, numa consulta só.
func (p *paginaConsulta) bloqueios(ctx context.Context, tx pgx.Tx, quem sessao.Identidade) error {
	for i := range p.ts {
		p.ts[i].BloqueadaPor = []string{}
	}
	if len(p.ids) == 0 {
		return nil
	}
	m := novoMontador(quem)
	rows, err := tx.Query(ctx, m.consultaBloqueios(p.ids), m.args...)
	if err != nil {
		return fmt.Errorf("dependências da consulta: %w", err)
	}
	var tarefa, espera pgtype.UUID
	_, err = pgx.ForEachRow(rows, []any{&tarefa, &espera}, func() error {
		p.cada(tarefa, func(t *ItemDaConsulta) { t.BloqueadaPor = append(t.BloqueadaPor, espera.String()) })
		return nil
	})
	if err != nil {
		return fmt.Errorf("ler dependências da consulta: %w", err)
	}
	return nil
}
