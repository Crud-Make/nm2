package conhecimento

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conhecimento/internal/db"
)

// CopiarFontesDoAgente liga ao agente novo o material do de origem, na transação do duplicar (spec 029, cenário 5).
func CopiarFontesDoAgente(ctx context.Context, tx pgx.Tx, tenant, de, para pgtype.UUID) error {
	if _, err := db.New(tx).CopiarFontesDoAgente(ctx, db.CopiarFontesDoAgenteParams{TenantID: tenant, De: de, Para: para}); err != nil {
		return fmt.Errorf("copiar fontes do agente: %w", err)
	}
	return nil
}
