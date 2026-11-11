package conversa

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
)

const (
	// presaApos é quanto a saída pode ficar em enviando antes de virar falha (spec 010, item 3).
	presaApos = 5 * time.Minute
	// presaMotivo é o que a tela mostra; a Meta pode ter entregue, por isso a conferência antes de reenviar.
	presaMotivo   = "A Meta não confirmou o envio em 5 min. Confira antes de reenviar."
	lotePresas    = 200
	rodadasPresas = 10 // teto por execução: o resto fica para a próxima, no minuto seguinte
)

// FalharPresasArgs é o job periódico que marca como falha a saída parada em enviando.
type FalharPresasArgs struct{}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (FalharPresasArgs) Kind() string { return "conversa.falhar_presas" }

// FalhadorDePresas é o worker do job conversa.falhar_presas.
type FalhadorDePresas struct {
	river.WorkerDefaults[FalharPresasArgs]
	pool *pgxpool.Pool
}

// NewFalhadorDePresas liga o worker ao pool.
func NewFalhadorDePresas(pool *pgxpool.Pool) *FalhadorDePresas { return &FalhadorDePresas{pool: pool} }

// Work atende a interface do River; o trabalho fica em FalharPresas, testável sem a fila.
func (w *FalhadorDePresas) Work(ctx context.Context, _ *river.Job[FalharPresasArgs]) error {
	_, err := FalharPresas(ctx, w.pool, time.Now())
	return err
}

// PresasPeriodico roda a cada minuto; único por minuto para não empilhar rodadas.
func PresasPeriodico() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(time.Minute), func() (river.JobArgs, *river.InsertOpts) {
		return FalharPresasArgs{}, &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByPeriod: time.Minute}}
	}, nil)
}

// FalharPresas marca falhou a saída em enviando criada há mais de 5 min, avisa a tela e a Central; nunca reenvia.
// O update só vale se a linha ainda está em enviando, então um MarcarEnviada que chegou antes vence.
// Devolve quantas marcou.
func FalharPresas(ctx context.Context, b Transacional, agora time.Time) (int, error) {
	total := 0
	for range rodadasPresas {
		n, err := falharLote(ctx, b, agora)
		total += n
		if err != nil || n < lotePresas {
			return total, err
		}
	}
	return total, nil
}

// falharLote marca um lote e abre, na mesma transação, um aviso por escritório que teve mensagem presa.
func falharLote(ctx context.Context, b Transacional, agora time.Time) (int, error) {
	n := 0
	err := pgx.BeginFunc(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		marcadas, err := q.FalharPresas(ctx, db.FalharPresasParams{
			Motivo: presaMotivo, Antes: pgtype.Timestamptz{Time: agora.Add(-presaApos), Valid: true}, Lote: lotePresas,
		})
		if err != nil {
			return fmt.Errorf("falhar presas: %w", err)
		}
		tenants := map[pgtype.UUID]struct{}{}
		for _, m := range marcadas {
			err := q.AvisarConversa(ctx, db.AvisarConversaParams{TenantID: m.TenantID, ConversaID: m.ConversaID, Tipo: AvisoMensagemAtualizada})
			if err != nil {
				return fmt.Errorf("avisar %s: %w", AvisoMensagemAtualizada, err)
			}
			tenants[m.TenantID] = struct{}{}
		}
		n = len(marcadas)
		return abrirPresas(ctx, tx, tenants)
	})
	if err != nil {
		return 0, err
	}
	return n, nil
}
