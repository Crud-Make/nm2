package tarefa

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// horaDaCobranca: a cobrança sai a partir das 8 h de São Paulo (spec 045, item 11).
const horaDaCobranca = 8

// CobrarArgs é o job da cobrança diária das tarefas.
type CobrarArgs struct{}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (CobrarArgs) Kind() string { return "tarefa.cobrar" }

// Cobrador é o worker do job tarefa.cobrar.
type Cobrador struct {
	river.WorkerDefaults[CobrarArgs]
	pool *pgxpool.Pool
}

// NewCobrador liga o worker ao banco.
func NewCobrador(pool *pgxpool.Pool) *Cobrador { return &Cobrador{pool: pool} }

// Work atende a interface do River; o trabalho fica em Cobrar, testável sem a fila.
func (w *Cobrador) Work(ctx context.Context, _ *river.Job[CobrarArgs]) error {
	return Cobrar(ctx, w.pool, time.Now())
}

// CobrancaPeriodica roda de hora em hora; antes das 8 h não faz nada e a marca do dia no banco deixa uma cobrança
// por tarefa por dia, então a primeira rodada depois das 8 h cobra e as outras (ou o servidor reiniciado) não repetem.
func CobrancaPeriodica() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(time.Hour), func() (river.JobArgs, *river.InsertOpts) {
		return CobrarArgs{}, &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByPeriod: time.Hour}}
	}, &river.PeriodicJobOpts{RunOnStart: true})
}

// Cobrar marca e abre, na mesma transação, o aviso da tarefa fatal (para os responsáveis) e o da urgente parada há 24 h
// (para o admin). O aviso aberto é um por tarefa (índice único da Central) e nomeia todos os responsáveis (spec
// 055-L1); a marca do dia por tarefa impede reabrir no dia, o que já dá uma cobrança por pessoa por tarefa por dia.
func Cobrar(ctx context.Context, pool *pgxpool.Pool, agora time.Time) error {
	local := agora.In(FusoSP)
	if local.Hour() < horaDaCobranca {
		return nil
	}
	hoje := pgtype.Date{Time: time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC), Valid: true}
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		fatais, err := q.MarcarCobrancaFatal(ctx, hoje)
		if err != nil {
			return fmt.Errorf("tarefas fatais a cobrar: %w", err)
		}
		paradas, err := q.MarcarEscalada(ctx, hoje)
		if err != nil {
			return fmt.Errorf("tarefas urgentes paradas: %w", err)
		}
		return aviso.AbrirLote(ctx, tx, avisosDaCobranca(fatais, paradas))
	})
}

// corpoAvisoPrivada é neutro: a Central é do escritório inteiro e a tarefa é de espaço privado.
const corpoAvisoPrivada = "Abra a tarefa para ver os detalhes."

func avisosDaCobranca(fatais []db.MarcarCobrancaFatalRow, paradas []db.MarcarEscaladaRow) []aviso.Novo {
	novos := make([]aviso.Novo, 0, len(fatais)+len(paradas))
	for _, f := range fatais {
		quem := "Sem responsável: atribua a alguém."
		switch {
		case f.Responsaveis > 1:
			quem = "Responsáveis: " + f.ResponsavelNome + "."
		case f.ResponsavelNome != "":
			quem = "Responsável: " + f.ResponsavelNome + "."
		}
		corpo := f.Descricao + " " + quem
		if f.Privada {
			corpo = corpoAvisoPrivada
		}
		novos = append(novos, aviso.Novo{TenantID: f.TenantID, Tipo: aviso.TarefaFatal, Gravidade: aviso.Critico,
			RefTipo: "tarefa", RefID: f.ID, Titulo: "Tarefa com prazo em " + f.Prazo.Time.In(FusoSP).Format("02/01 às 15:04"),
			Corpo: corpo})
	}
	for _, p := range paradas {
		corpo := p.Descricao
		if p.Privada {
			corpo = corpoAvisoPrivada
		}
		novos = append(novos, aviso.Novo{TenantID: p.TenantID, Tipo: aviso.TarefaParada, Gravidade: aviso.Critico,
			RefTipo: "tarefa", RefID: p.ID, Titulo: "Tarefa urgente sem andamento há 24 horas", Corpo: corpo})
	}
	return novos
}
