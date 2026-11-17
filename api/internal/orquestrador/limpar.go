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

// LimparArgs é o job diário que apaga as decisões sem proposta com mais de 30 dias (spec 044, "Dados") e expira as
// propostas do agente da equipe abertas há 7 dias (spec 057).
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

// Work apaga e expira em lotes, de todos os escritórios.
func (l *Limpador) Work(ctx context.Context, _ *river.Job[LimparArgs]) error {
	q := db.New(l.pool)
	apagadas, err := emLotes(ctx, q.ApagarDecisoesAntigas)
	if err != nil {
		return fmt.Errorf("limpar decisões: %w", err)
	}
	expiradas, err := emLotes(ctx, q.ExpirarPropostasInternas)
	if err != nil {
		return fmt.Errorf("expirar propostas do agente interno: %w", err)
	}
	slog.InfoContext(ctx, "orquestrador.decisoes_limpas", "quantidade", apagadas, "propostas_expiradas", expiradas)
	return nil
}

// emLotes repete o passo até um lote vir menor que o limite.
func emLotes(ctx context.Context, passo func(context.Context, int32) (int64, error)) (int64, error) {
	var total int64
	for {
		n, err := passo(ctx, loteLimpeza)
		if err != nil {
			return total, err
		}
		total += n
		if n < loteLimpeza {
			return total, nil
		}
	}
}

// LimpezaPeriodica roda a limpeza a cada 24 h.
func LimpezaPeriodica() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(24*time.Hour), func() (river.JobArgs, *river.InsertOpts) {
		return LimparArgs{}, nil
	}, nil)
}
