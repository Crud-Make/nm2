package webhook

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/captacao/internal/db"
)

// ApagarDestino apaga o destino e, em cascata, o histórico; jobs na fila acham a entrega sumida e terminam.
func (m *Modulo) ApagarDestino(ctx context.Context, tenantID, id pgtype.UUID) error {
	n, err := db.New(m.pool).ApagarDestinoWebhook(ctx, db.ApagarDestinoWebhookParams{TenantID: tenantID, ID: id})
	if err != nil {
		return fmt.Errorf("apagar destino: %w", err)
	}
	if n == 0 {
		return ErrNaoEncontrado
	}
	return nil
}
