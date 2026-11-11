package tarefa

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// lotePurga é quantos itens da lixeira cada transação apaga de verdade.
const lotePurga = 500

// PurgarLixeiraArgs é o job diário da lixeira do ClickNM (spec 055-A2, A DEFINIR 6).
type PurgarLixeiraArgs struct{}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (PurgarLixeiraArgs) Kind() string { return "tarefa.purgar_lixeira" }

// PurgadorDaLixeira é o worker do job tarefa.purgar_lixeira.
type PurgadorDaLixeira struct {
	river.WorkerDefaults[PurgarLixeiraArgs]
	pool *pgxpool.Pool
}

// NewPurgadorDaLixeira liga o worker ao banco.
func NewPurgadorDaLixeira(pool *pgxpool.Pool) *PurgadorDaLixeira {
	return &PurgadorDaLixeira{pool: pool}
}

// Work atende a interface do River; o trabalho fica em PurgarLixeira, testável sem a fila.
func (w *PurgadorDaLixeira) Work(ctx context.Context, _ *river.Job[PurgarLixeiraArgs]) error {
	_, err := PurgarLixeira(ctx, w.pool, time.Now())
	return err
}

// PurgaDaLixeiraPeriodica roda às 03:30 de São Paulo e na subida; a purga é idempotente, a rodada extra não acha nada.
func PurgaDaLixeiraPeriodica() *river.PeriodicJob {
	return river.NewPeriodicJob(diarioSP{hora: 3, minuto: 30}, func() (river.JobArgs, *river.InsertOpts) {
		return PurgarLixeiraArgs{}, &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByPeriod: time.Hour}}
	}, &river.PeriodicJobOpts{RunOnStart: true})
}

// PurgarLixeira apaga de verdade, em lotes, os espaços, pastas, listas e campos na lixeira há mais de 30 dias, de
// todos os escritórios; devolve quantos itens saíram.
func PurgarLixeira(ctx context.Context, pool *pgxpool.Pool, agora time.Time) (int, error) {
	antes := pgtype.Timestamptz{Time: prazoDaLixeira(agora), Valid: true}
	total := 0
	for {
		n, err := purgarLote(ctx, pool, antes)
		total += n
		if err != nil || n < lotePurga {
			if total > 0 {
				slog.InfoContext(ctx, "tarefa: lixeira purgada", "itens", total)
			}
			return total, err
		}
	}
}

// purgarLote: na mesma transação, as tarefas das listas que vão sumir saem antes dos nós (o RESTRICT de
// tarefas.status_id barraria o cascade dos status).
func purgarLote(ctx context.Context, pool *pgxpool.Pool, antes pgtype.Timestamptz) (int, error) {
	n := 0
	err := eventos.EmTransacao(ctx, pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		itens, err := q.ItensParaPurgar(ctx, db.ItensParaPurgarParams{Limite: lotePurga, AntesDe: antes})
		if err != nil || len(itens) == 0 {
			return embrulhar("itens para purgar", err)
		}
		n = len(itens)
		var tenants, ids []pgtype.UUID
		var tipos []string
		for _, i := range itens {
			tenants, tipos, ids = append(tenants, i.TenantID), append(tipos, i.Tipo), append(ids, i.ID)
		}
		if _, err := q.PurgarTarefasDaLixeira(ctx, db.PurgarTarefasDaLixeiraParams{AntesDe: antes, TenantIds: tenants,
			Tipos: tipos, Ids: ids}); err != nil {
			return embrulhar("purgar tarefas", err)
		}
		return embrulhar("purgar lixeira", q.PurgarLixeira(ctx, db.PurgarLixeiraParams{AntesDe: antes, TenantIds: tenants,
			Tipos: tipos, Ids: ids}))
	})
	return n, err
}
