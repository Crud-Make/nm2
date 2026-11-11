package automacao

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/automacao/internal/db"
)

// RetomarArgs é a rede de segurança das execuções que esperavam o horário: o job delas dorme até aguardar_ate e,
// se ele se perdeu, este põe outro (o único por execução impede o segundo).
type RetomarArgs struct{}

// Kind identifica o job no River.
func (RetomarArgs) Kind() string { return "automacao.retomar_aguardando" }

// Retomador é o worker que reenfileira as vencidas.
type Retomador struct {
	river.WorkerDefaults[RetomarArgs]
	m *Modulo
}

// NewRetomador recebe o módulo do main.
func NewRetomador(m *Modulo) *Retomador { return &Retomador{m: m} }

// Work põe um job por execução vencida, até 100 por rodada.
func (r *Retomador) Work(ctx context.Context, _ *river.Job[RetomarArgs]) error {
	return r.m.retomar(ctx)
}

// RetomadaPeriodica roda a cada minuto.
func RetomadaPeriodica() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(time.Minute), func() (river.JobArgs, *river.InsertOpts) {
		return RetomarArgs{}, nil
	}, nil)
}

func (m *Modulo) retomar(ctx context.Context) error {
	vencidas, err := db.New(m.pool).ExecucoesAguardandoVencidas(ctx)
	if err != nil {
		return fmt.Errorf("execuções vencidas: %w", err)
	}
	jobs := make([]river.InsertManyParams, len(vencidas))
	for i, v := range vencidas {
		jobs[i] = river.InsertManyParams{Args: ExecutarArgs{TenantID: v.TenantID, ExecucaoID: v.ID}}
	}
	return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error { return enfileirar(ctx, tx, jobs) })
}
