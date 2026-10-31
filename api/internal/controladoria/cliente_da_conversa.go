package controladoria

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
)

// PastaDaConversa é a pasta ativa a que o contato da conversa está ligado; AdvogadoID inválido quando não há.
type PastaDaConversa struct {
	ClienteID  pgtype.UUID
	AdvogadoID pgtype.UUID
}

// ClienteDaConversa acha a pasta pelo contato da conversa (spec 044, cenário 1); ok false quando não há pasta ativa.
func ClienteDaConversa(ctx context.Context, b Banco, tenantID, conversaID pgtype.UUID) (p PastaDaConversa, ok bool, err error) {
	r, err := db.New(b).ClienteDaConversa(ctx, db.ClienteDaConversaParams{TenantID: tenantID, ConversaID: conversaID})
	if errors.Is(err, pgx.ErrNoRows) {
		return PastaDaConversa{}, false, nil
	}
	if err != nil {
		return PastaDaConversa{}, false, fmt.Errorf("pasta da conversa: %w", err)
	}
	return PastaDaConversa{ClienteID: r.ClienteID, AdvogadoID: r.AdvogadoID}, true, nil
}
