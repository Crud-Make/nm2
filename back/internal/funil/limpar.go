package funil

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/funil/internal/db"
)

// LimparArgs é o job diário que apaga os pareceres com mais de 30 dias (spec 036, tabela pareceres_contato).
type LimparArgs struct{}

// Kind identifica o job no River.
func (LimparArgs) Kind() string { return "funil.limpar_pareceres" }

// Limpador é o worker da limpeza.
type Limpador struct {
	river.WorkerDefaults[LimparArgs]
	pool *pgxpool.Pool
}

// NewLimpador recebe o pool do main.
func NewLimpador(pool *pgxpool.Pool) *Limpador { return &Limpador{pool: pool} }

// Work apaga em lotes de 1000 até não sobrar nada, de todos os escritórios.
func (l *Limpador) Work(ctx context.Context, _ *river.Job[LimparArgs]) error {
	var total int64
	for {
		n, err := db.New(l.pool).LimparPareceresAntigos(ctx)
		if err != nil {
			return fmt.Errorf("limpar pareceres: %w", err)
		}
		total += n
		if n == 0 {
			slog.InfoContext(ctx, "funil.pareceres_limpos", "quantidade", total)
			return nil
		}
	}
}

// LimpezaPeriodica roda a limpeza a cada 24 h.
func LimpezaPeriodica() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(24*time.Hour), func() (river.JobArgs, *river.InsertOpts) {
		return LimparArgs{}, nil
	}, nil)
}
