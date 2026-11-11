package controladoria

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/controladoria/internal/db"
)

// ClienteDaConversa acha a pasta ativa pelo contato da conversa (spec 044, cenário 1); ok false quando não há.
func ClienteDaConversa(ctx context.Context, b Banco, tenantID, conversaID pgtype.UUID) (cliente pgtype.UUID, ok bool, err error) {
	cliente, err = db.New(b).ClienteDaConversa(ctx, db.ClienteDaConversaParams{TenantID: tenantID, ConversaID: conversaID})
	if errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, false, nil
	}
	if err != nil {
		return pgtype.UUID{}, false, fmt.Errorf("pasta da conversa: %w", err)
	}
	return cliente, true, nil
}
