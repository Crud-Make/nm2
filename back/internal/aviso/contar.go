package aviso

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/aviso/internal/db"
)

// Contar é o número do sino: todos os abertos do tenant, sem limite.
func Contar(ctx context.Context, d DBTX, tenantID pgtype.UUID) (int64, error) {
	n, err := db.New(d).ContarAbertos(ctx, tenantID)
	if err != nil {
		return 0, fmt.Errorf("contar avisos: %w", err)
	}
	return n, nil
}
