package agente

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/aviso"
)

// intervaloCobranca é de quanto em quanto o job procura consultas paradas; a régua de 24 h fica na query (cenário 10).
const intervaloCobranca = 15 * time.Minute

// CobrarConsultasArgs é o job periódico que cobra da equipe a consulta parada há 24 h (cenário 10).
type CobrarConsultasArgs struct{}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (CobrarConsultasArgs) Kind() string { return "agente.cobrar_consultas" }

// Cobrador é o worker do job agente.cobrar_consultas.
type Cobrador struct {
	river.WorkerDefaults[CobrarConsultasArgs]
	pool *pgxpool.Pool
}

// NewCobrador liga o worker ao pool.
func NewCobrador(pool *pgxpool.Pool) *Cobrador { return &Cobrador{pool: pool} }

// Work atende a interface do River; o trabalho fica em CobrarConsultas, testável sem a fila.
func (c *Cobrador) Work(ctx context.Context, _ *river.Job[CobrarConsultasArgs]) error {
	_, err := CobrarConsultas(ctx, c.pool)
	return err
}

// CobrancaPeriodica roda a cada 15 min; única por período para não empilhar rodadas.
func CobrancaPeriodica() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(intervaloCobranca), func() (river.JobArgs, *river.InsertOpts) {
		return CobrarConsultasArgs{}, &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByPeriod: intervaloCobranca}}
	}, nil)
}

// CobrarConsultas conta a cobrança e abre o aviso na mesma transação, no máximo 3 por consulta; contar não mexe na
// data da consulta. Cada cobrança troca o aviso anterior, para ele voltar ao topo da Central. Devolve quantas cobrou.
func CobrarConsultas(ctx context.Context, pool *pgxpool.Pool) (int, error) {
	var cobradas []db.CobrarConsultasParadasRow
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var err error
		if cobradas, err = db.New(tx).CobrarConsultasParadas(ctx); err != nil {
			return fmt.Errorf("cobrar consultas paradas: %w", err)
		}
		for _, c := range cobradas {
			err := aviso.Trocar(ctx, tx, aviso.Novo{
				TenantID: c.TenantID, Tipo: aviso.ConsultaEquipe, Gravidade: aviso.Atencao, RefTipo: "conversa", RefID: c.ConversaID,
				Titulo: fmt.Sprintf("Consulta à equipe sem resposta (cobrança %d de 3)", c.Cobrancas),
				Corpo:  "O atendimento automático pediu ajuda há mais de 24 h e o cliente espera a resposta.",
			})
			if err != nil {
				return fmt.Errorf("aviso da cobrança: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	for _, c := range cobradas {
		slog.InfoContext(ctx, "agente: consulta cobrada", "tenant_id", c.TenantID.String(), "consulta_id", c.ID.String(),
			"cobrancas", c.Cobrancas)
	}
	return len(cobradas), nil
}
