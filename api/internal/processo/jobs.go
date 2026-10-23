package processo

import (
	"context"
	"time"

	"github.com/riverqueue/river"
)

// LerEmailsArgs é o job periódico que lê as caixas conectadas.
type LerEmailsArgs struct{}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (LerEmailsArgs) Kind() string { return "processo.ler_emails" }

// LeitorEmails é o worker do job processo.ler_emails.
type LeitorEmails struct {
	river.WorkerDefaults[LerEmailsArgs]
	modulo *Modulo
}

// NewLeitorEmails liga o worker ao módulo.
func NewLeitorEmails(m *Modulo) *LeitorEmails {
	return &LeitorEmails{modulo: m}
}

// Work atende a interface do River; o trabalho fica em LerEmails, testável sem a fila.
func (w *LeitorEmails) Work(ctx context.Context, _ *river.Job[LerEmailsArgs]) error {
	return w.modulo.LerEmails(ctx)
}

// LeituraPeriodica roda a cada minuto; único por minuto para não empilhar rodadas.
func LeituraPeriodica() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(time.Minute), func() (river.JobArgs, *river.InsertOpts) {
		return LerEmailsArgs{}, &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByPeriod: time.Minute}}
	}, &river.PeriodicJobOpts{RunOnStart: true})
}
