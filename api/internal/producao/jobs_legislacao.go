package producao

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
)

// CarregarLegislacaoArgs é o job legislacao.carregar (spec 034, Contrato).
// Todas recarrega cada norma (botão e mês); sem ele, só a que falta (subida).
type CarregarLegislacaoArgs struct {
	Todas bool `json:"todas"`
}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (CarregarLegislacaoArgs) Kind() string { return "legislacao.carregar" }

// InsertOpts deixa um só job de cada tipo de carga por hora: o botão apertado duas vezes não soma cargas,
// e a checagem da subida não engole o botão.
func (CarregarLegislacaoArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: river.UniqueOpts{ByArgs: true, ByPeriod: time.Hour}}
}

// Carregador é o worker do job legislacao.carregar.
type Carregador struct {
	river.WorkerDefaults[CarregarLegislacaoArgs]
	pool  *pgxpool.Pool
	fonte Fonte
	emb   Embedder
}

// NovoCarregador liga o worker ao banco, à fonte oficial e ao embedding com a chave da plataforma (spec 054, Q5).
func NovoCarregador(pool *pgxpool.Pool, f Fonte, emb Embedder) *Carregador {
	return &Carregador{pool: pool, fonte: f, emb: emb}
}

// Work atende a interface do River; a norma que falha volta com a espera crescente do River.
func (w *Carregador) Work(ctx context.Context, job *river.Job[CarregarLegislacaoArgs]) error {
	return CarregarLegislacao(ctx, w.pool, w.fonte, w.emb, job.Args.Todas)
}

// Timeout cobre as 13 normas, cada uma com até 60 s de download e os lotes de embedding.
func (w *Carregador) Timeout(*river.Job[CarregarLegislacaoArgs]) time.Duration {
	return 30 * time.Minute
}

// CargasPeriodicas agenda a carga: na subida só a norma que falta; uma vez por mês, todas (spec 034-B, item 18, A DEFINIR 10).
// Deploy com tudo carregado não baixa nada.
func CargasPeriodicas() []*river.PeriodicJob {
	mes := river.PeriodicInterval(30 * 24 * time.Hour)
	return []*river.PeriodicJob{
		river.NewPeriodicJob(mes, func() (river.JobArgs, *river.InsertOpts) {
			return CarregarLegislacaoArgs{}, nil
		}, &river.PeriodicJobOpts{RunOnStart: true}),
		river.NewPeriodicJob(mes, func() (river.JobArgs, *river.InsertOpts) {
			return CarregarLegislacaoArgs{Todas: true}, nil
		}, nil),
	}
}
