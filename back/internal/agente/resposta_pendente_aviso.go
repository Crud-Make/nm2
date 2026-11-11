package agente

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/back/internal/aviso"
)

// Prazo do rascunho sem decisão até o aviso na Central e de quanto em quanto o job procura (spec 053, cenário 5).
const (
	prazoRespostaPendente    = 2 * time.Hour
	intervaloAvisoDoRascunho = 15 * time.Minute
	tituloRespostaPendente   = "Resposta do agente esperando aprovação"
)

// AvisarRascunhosArgs é o job periódico do aviso do rascunho esquecido.
type AvisarRascunhosArgs struct{}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (AvisarRascunhosArgs) Kind() string { return "agente.avisar_rascunhos" }

// AvisadorDeRascunhos é o worker do job agente.avisar_rascunhos.
type AvisadorDeRascunhos struct {
	river.WorkerDefaults[AvisarRascunhosArgs]
	pool *pgxpool.Pool
}

// NewAvisadorDeRascunhos liga o worker ao pool.
func NewAvisadorDeRascunhos(pool *pgxpool.Pool) *AvisadorDeRascunhos {
	return &AvisadorDeRascunhos{pool: pool}
}

// Work atende a interface do River; o trabalho fica em AvisarRascunhos, testável sem a fila.
func (a *AvisadorDeRascunhos) Work(ctx context.Context, _ *river.Job[AvisarRascunhosArgs]) error {
	return AvisarRascunhos(ctx, a.pool, time.Now())
}

// AvisoDeRascunhosPeriodico roda a cada 15 min; único por período para não empilhar rodadas.
func AvisoDeRascunhosPeriodico() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(intervaloAvisoDoRascunho), func() (river.JobArgs, *river.InsertOpts) {
		return AvisarRascunhosArgs{}, &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByPeriod: intervaloAvisoDoRascunho}}
	}, nil)
}

// AvisarRascunhos abre o aviso da conversa com rascunho pendente há mais de 2 h. Um aviso por rascunho: o espaçamento
// é a idade do rascunho, então um igual (mesmo já resolvido) nascido depois dele barra o segundo.
func AvisarRascunhos(ctx context.Context, pool *pgxpool.Pool, agora time.Time) error {
	vencidos, err := db.New(pool).RascunhosPendentesVencidos(ctx, pgtype.Timestamptz{Time: agora.Add(-prazoRespostaPendente), Valid: true})
	if err != nil {
		return fmt.Errorf("rascunhos vencidos: %w", err)
	}
	for _, v := range vencidos {
		err := aviso.AbrirEspacado(ctx, pool, aviso.Novo{
			TenantID: v.TenantID, Tipo: aviso.ConversaAguardando, Gravidade: aviso.Atencao, Titulo: tituloRespostaPendente,
			Corpo: "O agente escreveu a resposta há mais de 2 h e ninguém enviou, editou ou descartou.", RefTipo: "conversa",
			RefID: v.ConversaID,
		}, agora.Sub(v.CriadoEm.Time))
		if err != nil {
			return fmt.Errorf("aviso do rascunho: %w", err)
		}
	}
	return nil
}
