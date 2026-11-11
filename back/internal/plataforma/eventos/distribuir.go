package eventos

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos/internal/db"
)

// DistribuirArgs é o job que abre um eventos.entregar por assinante em job. PorRegra leva a marca do anti-laço,
// que o contexto não atravessa.
type DistribuirArgs struct {
	TenantID pgtype.UUID `json:"tenantId"`
	EventoID pgtype.UUID `json:"eventoId"`
	PorRegra bool        `json:"porRegra,omitempty"`
}

// Kind identifica o job no River.
func (DistribuirArgs) Kind() string { return "eventos.distribuir" }

// Distribuidor é o worker da distribuição.
type Distribuidor struct {
	river.WorkerDefaults[DistribuirArgs]
	pool *pgxpool.Pool
}

// NewDistribuidor recebe o pool do main.
func NewDistribuidor(pool *pgxpool.Pool) *Distribuidor { return &Distribuidor{pool: pool} }

// Work cria as entregas e marca o evento distribuído na mesma transação; sem assinante, só marca (cenário 9).
func (d *Distribuidor) Work(ctx context.Context, job *river.Job[DistribuirArgs]) error {
	a := job.Args
	return pgx.BeginFunc(ctx, d.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		ev, err := q.BuscarEvento(ctx, db.BuscarEventoParams{TenantID: a.TenantID, ID: a.EventoID})
		if errors.Is(err, pgx.ErrNoRows) { // apagado ou de outro tenant: tentar de novo não muda nada
			return river.JobCancel(fmt.Errorf("evento %s não existe: %w", a.EventoID, err))
		}
		if err != nil {
			return fmt.Errorf("buscar evento %s: %w", a.EventoID, err)
		}
		var entregas []river.JobArgs
		for _, s := range assinantesDe(Nome(ev.Nome)) {
			if s.emJob != nil {
				entregas = append(entregas, EntregarArgs{TenantID: a.TenantID, EventoID: a.EventoID, Assinante: s.nome, PorRegra: a.PorRegra})
			}
		}
		if len(entregas) > 0 {
			if err := enfileirar(ctx, tx, entregas...); err != nil {
				return err
			}
		}
		if _, err := q.MarcarDistribuido(ctx, db.MarcarDistribuidoParams{TenantID: a.TenantID, ID: a.EventoID}); err != nil {
			return fmt.Errorf("marcar distribuído %s: %w", a.EventoID, err)
		}
		return nil
	})
}
