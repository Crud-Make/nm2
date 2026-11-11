package orquestrador

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/orquestrador/internal/db"
)

const loteLimpeza = 1000

// LimparArgs é o job diário que apaga as decisões sem proposta com mais de 30 dias (spec 044, "Dados").
type LimparArgs struct{}

// Kind identifica o job no River.
func (LimparArgs) Kind() string { return "orquestrador.limpar" }

// Limpador é o worker da retenção das decisões.
type Limpador struct {
	river.WorkerDefaults[LimparArgs]
	pool *pgxpool.Pool
}

// NewLimpador recebe o pool do main.
func NewLimpador(pool *pgxpool.Pool) *Limpador { return &Limpador{pool: pool} }

// Work apaga em lotes, de todos os escritórios.
func (l *Limpador) Work(ctx context.Context, _ *river.Job[LimparArgs]) error {
	var total int64
	for {
		n, err := db.New(l.pool).ApagarDecisoesAntigas(ctx, loteLimpeza)
		if err != nil {
			return fmt.Errorf("limpar decisões: %w", err)
		}
		total += n
		if n < loteLimpeza {
			break
		}
	}
	slog.InfoContext(ctx, "orquestrador.decisoes_limpas", "quantidade", total)
	return nil
}

// LimpezaPeriodica roda a limpeza a cada 24 h.
func LimpezaPeriodica() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(24*time.Hour), func() (river.JobArgs, *river.InsertOpts) {
		return LimparArgs{}, nil
	}, nil)
}
