package processo

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// TemProcessos diz se o tenant tem algum processo (Bom dia, spec 093: sem isso, fonte sem dados).
func TemProcessos(ctx context.Context, b Banco, tenant pgtype.UUID) (bool, error) {
	t, err := db.New(b).TemProcessos(ctx, tenant)
	if err != nil {
		return false, fmt.Errorf("existência de dados (%s): %w", "TemProcessos", err)
	}
	return t, nil
}
