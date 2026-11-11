package eventos

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos/internal/db"
)

// Retencao é quanto o evento distribuído fica guardado (cenário 6).
const Retencao = 30 * 24 * time.Hour

const loteLimpeza = 1000

// LimparArgs é o job diário da retenção.
type LimparArgs struct{}

// Kind identifica o job no River.
func (LimparArgs) Kind() string { return "eventos.limpar" }

// Limpador é o worker da retenção.
type Limpador struct {
	river.WorkerDefaults[LimparArgs]
	pool *pgxpool.Pool
}

// NewLimpador recebe o pool do main.
func NewLimpador(pool *pgxpool.Pool) *Limpador { return &Limpador{pool: pool} }

// Work apaga em lotes, de todos os escritórios, os distribuídos com mais de 30 dias.
func (l *Limpador) Work(ctx context.Context, _ *river.Job[LimparArgs]) error {
	corte := pgtype.Timestamptz{Time: time.Now().Add(-Retencao), Valid: true}
	var total int64
	for {
		n, err := db.New(l.pool).ApagarDistribuidosAntes(ctx, db.ApagarDistribuidosAntesParams{Corte: corte, Limite: loteLimpeza})
		if err != nil {
			return fmt.Errorf("limpar eventos: %w", err)
		}
		total += n
		if n < loteLimpeza {
			break
		}
	}
	slog.InfoContext(ctx, "eventos.limpos", "quantidade", total)
	return nil
}

// LimpezaPeriodica roda a limpeza a cada 24 h.
func LimpezaPeriodica() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(24*time.Hour), func() (river.JobArgs, *river.InsertOpts) {
		return LimparArgs{}, nil
	}, nil)
}
