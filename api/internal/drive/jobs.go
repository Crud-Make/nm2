package drive

import (
	"context"
	"time"

	"github.com/riverqueue/river"
)

// ImportarArgs é o job periódico que importa os Drives conectados.
type ImportarArgs struct{}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (ImportarArgs) Kind() string { return "drive.importar" }

// Importador é o worker do job drive.importar.
type Importador struct {
	river.WorkerDefaults[ImportarArgs]
	modulo *Modulo
}

// NewImportador liga o worker ao módulo.
func NewImportador(m *Modulo) *Importador { return &Importador{modulo: m} }

// Timeout cobre a rodada de até 200 downloads (até 200 MB cada).
func (*Importador) Timeout(*river.Job[ImportarArgs]) time.Duration { return 15 * time.Minute }

// Work atende a interface do River; o trabalho fica em Importar, testável sem a fila.
func (w *Importador) Work(ctx context.Context, _ *river.Job[ImportarArgs]) error {
	return w.modulo.Importar(ctx)
}

// ImportacaoPeriodica roda a cada 5 minutos; única por período para não empilhar rodadas.
func ImportacaoPeriodica() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(5*time.Minute), func() (river.JobArgs, *river.InsertOpts) {
		return ImportarArgs{}, &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByPeriod: 5 * time.Minute}}
	}, &river.PeriodicJobOpts{RunOnStart: true})
}
