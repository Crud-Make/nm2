package webhook

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/captacao/internal/db"
)

// Reenviar devolve a entrega à fila com o mesmo idEntrega, tenha ela saído ou falhado (item 15).
func (m *Modulo) Reenviar(ctx context.Context, tenantID, id pgtype.UUID) (Entrega, error) {
	var e db.EntregaWebhookRow
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		var err error
		e, err = q.EntregaWebhook(ctx, db.EntregaWebhookParams{TenantID: tenantID, ID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrado
		}
		if err != nil {
			return fmt.Errorf("ler entrega: %w", err)
		}
		if _, err := q.ReenfileirarEntregaWebhook(ctx, db.ReenfileirarEntregaWebhookParams{Corpo: e.Corpo, TenantID: tenantID, ID: id}); err != nil {
			return fmt.Errorf("reenfileirar: %w", err)
		}
		e.Status = "pendente"
		return enfileirar(ctx, tx, tenantID, []pgtype.UUID{id})
	})
	if err != nil {
		return Entrega{}, err
	}
	return Entrega{
		ID: e.ID, IDEntrega: e.IDEntrega, Evento: e.Evento, CriadaEm: e.CriadaEm.Time, EntregueEm: e.EntregueEm.Time,
		Status: e.Status, Tentativas: int(e.Tentativas), UltimoStatusHTTP: int(e.UltimoStatusHttp.Int32), UltimoErro: e.UltimoErro.String,
	}, nil
}
