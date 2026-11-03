package producao

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
)

// CarregarLegislacaoArgs é o job legislacao.carregar (spec 034, Contrato).
type CarregarLegislacaoArgs struct{}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (CarregarLegislacaoArgs) Kind() string { return "legislacao.carregar" }

// InsertOpts deixa um só job da carga por hora: o botão apertado duas vezes e o periódico não somam cargas.
func (CarregarLegislacaoArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: river.UniqueOpts{ByPeriod: time.Hour}}
}

// Carregador é o worker do job legislacao.carregar.
type Carregador struct {
	river.WorkerDefaults[CarregarLegislacaoArgs]
	pool  *pgxpool.Pool
	fonte Fonte
}

// NovoCarregador liga o worker ao banco e à fonte oficial.
func NovoCarregador(pool *pgxpool.Pool, f Fonte) *Carregador {
	return &Carregador{pool: pool, fonte: f}
}

// Work atende a interface do River; a norma que falha volta com a espera crescente do River.
func (w *Carregador) Work(ctx context.Context, _ *river.Job[CarregarLegislacaoArgs]) error {
	return CarregarLegislacao(ctx, w.pool, w.fonte)
}

// Timeout cobre as 10 normas, cada uma com até 60 s de download.
func (w *Carregador) Timeout(*river.Job[CarregarLegislacaoArgs]) time.Duration {
	return 15 * time.Minute
}

// CargaPeriodica roda na subida e uma vez por mês (A DEFINIR 10, proposta).
func CargaPeriodica() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(30*24*time.Hour), func() (river.JobArgs, *river.InsertOpts) {
		return CarregarLegislacaoArgs{}, nil
	}, &river.PeriodicJobOpts{RunOnStart: true})
}
