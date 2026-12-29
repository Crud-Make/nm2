package orquestrador

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
)

const loteLimpeza = 1000

// LimparArgs é o job diário que expira as propostas do agente da equipe abertas há 7 dias (spec 057).
type LimparArgs struct{}

// Kind identifica o job no River.
func (LimparArgs) Kind() string { return "orquestrador.limpar" }

// Limpador é o worker que expira as propostas.
type Limpador struct {
	river.WorkerDefaults[LimparArgs]
	pool *pgxpool.Pool
}

// NewLimpador recebe o pool do main.
func NewLimpador(pool *pgxpool.Pool) *Limpador { return &Limpador{pool: pool} }

// Work expira em lotes, de todos os escritórios.
func (l *Limpador) Work(ctx context.Context, _ *river.Job[LimparArgs]) error {
	var total int64
	for {
		n, err := db.New(l.pool).ExpirarPropostasInternas(ctx, loteLimpeza)
		if err != nil {
			return fmt.Errorf("expirar propostas do agente interno: %w", err)
		}
		total += n
		if n < loteLimpeza {
			break
		}
	}
	slog.InfoContext(ctx, "orquestrador.propostas_expiradas", "quantidade", total)
	return nil
}

// LimpezaPeriodica roda a limpeza a cada 24 h.
func LimpezaPeriodica() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(24*time.Hour), func() (river.JobArgs, *river.InsertOpts) {
		return LimparArgs{}, nil
	}, nil)
}
