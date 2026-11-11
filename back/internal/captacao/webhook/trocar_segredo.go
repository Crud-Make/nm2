package webhook

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/captacao/internal/db"
)

// TrocarSegredo gera um segredo novo; o atual vira o anterior e assina junto por 24 h.
func (m *Modulo) TrocarSegredo(ctx context.Context, tenantID, id pgtype.UUID) (string, error) {
	segredo, cifrado, err := m.cifrarSegredo(tenantID)
	if err != nil {
		return "", err
	}
	n, err := db.New(m.pool).TrocarSegredoDestinoWebhook(ctx, db.TrocarSegredoDestinoWebhookParams{
		SegredoCifrado: cifrado, TenantID: tenantID, ID: id,
	})
	if err != nil {
		return "", fmt.Errorf("trocar segredo: %w", err)
	}
	if n == 0 {
		return "", ErrNaoEncontrado
	}
	return segredo, nil
}
