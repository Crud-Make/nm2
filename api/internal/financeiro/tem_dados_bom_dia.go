package financeiro

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/financeiro/internal/db"
)

// TemHonorarios diz se o tenant tem algum honorário (Bom dia, spec 093: sem isso, fonte sem dados).
func TemHonorarios(ctx context.Context, b Banco, tenant pgtype.UUID) (bool, error) {
	t, err := db.New(b).TemHonorarios(ctx, tenant)
	if err != nil {
		return false, fmt.Errorf("existência de dados (%s): %w", "TemHonorarios", err)
	}
	return t, nil
}
