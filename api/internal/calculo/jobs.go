package calculo

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
)

// ImportarIndicesArgs é o job que importa os índices do Bacen.
type ImportarIndicesArgs struct{}

// Kind identifica o job no River (spec 035); mudar o nome órfã os jobs já na fila.
func (ImportarIndicesArgs) Kind() string { return "importa-indices-bacen" }

// Importador é o worker do job importa-indices-bacen.
type Importador struct {
	river.WorkerDefaults[ImportarIndicesArgs]
	pool  *pgxpool.Pool
	bacen Bacen
}

// NewImportador liga o worker ao banco e ao SGS.
func NewImportador(pool *pgxpool.Pool, b Bacen) *Importador {
	return &Importador{pool: pool, bacen: b}
}

// Work atende a interface do River; a falha volta com a espera crescente do River.
func (w *Importador) Work(ctx context.Context, _ *river.Job[ImportarIndicesArgs]) error {
	return ImportarIndices(ctx, w.pool, w.bacen, time.Now())
}

// Timeout cobre as séries com as janelas de 10 anos (a meta SELIC diária pesa mais).
func (w *Importador) Timeout(*river.Job[ImportarIndicesArgs]) time.Duration { return 10 * time.Minute }

// ImportacaoPeriodica roda na subida e uma vez por mês; única por dia para várias réplicas não repetirem.
func ImportacaoPeriodica() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(30*24*time.Hour), func() (river.JobArgs, *river.InsertOpts) {
		return ImportarIndicesArgs{}, &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByPeriod: 24 * time.Hour}}
	}, &river.PeriodicJobOpts{RunOnStart: true})
}
