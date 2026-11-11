package webhook

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/captacao/internal/db"
)

// LimparArgs é o job diário que apaga o histórico com mais de 30 dias (item 14).
type LimparArgs struct{}

// Kind identifica o job no River.
func (LimparArgs) Kind() string { return "webhook.limpar_entregas" }

// Limpador é o worker da limpeza.
type Limpador struct {
	river.WorkerDefaults[LimparArgs]
	pool *pgxpool.Pool
}

// NewLimpador recebe o pool do main.
func NewLimpador(pool *pgxpool.Pool) *Limpador { return &Limpador{pool: pool} }

// Work apaga de todos os escritórios de uma vez; não devolve dado.
func (l *Limpador) Work(ctx context.Context, _ *river.Job[LimparArgs]) error {
	n, err := db.New(l.pool).ApagarEntregasWebhookAntigas(ctx)
	if err != nil {
		return fmt.Errorf("limpar entregas: %w", err)
	}
	slog.InfoContext(ctx, "webhook_saida.entregas_limpas", "quantidade", n)
	return nil
}

// LimpezaPeriodica roda a limpeza a cada 24 h.
func LimpezaPeriodica() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(24*time.Hour), func() (river.JobArgs, *river.InsertOpts) {
		return LimparArgs{}, nil
	}, nil)
}
