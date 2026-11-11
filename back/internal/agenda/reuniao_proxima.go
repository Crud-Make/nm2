package agenda

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agenda/internal/db"
)

// TemReuniaoAte diz se a conversa tem reunião marcada que começa até ate (e ainda não acabou).
func TemReuniaoAte(ctx context.Context, b db.DBTX, tenantID, conversaID pgtype.UUID, ate time.Time) (bool, error) {
	tem, err := db.New(b).TemReuniaoAte(ctx, db.TemReuniaoAteParams{
		TenantID: tenantID, ConversaID: conversaID, Ate: pgtype.Timestamptz{Time: ate, Valid: true},
	})
	if err != nil {
		return false, fmt.Errorf("reunião próxima: %w", err)
	}
	return tem, nil
}
