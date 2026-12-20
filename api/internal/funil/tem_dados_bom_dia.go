package funil

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/funil/internal/db"
)

// FunilTemDados diz se o funil tem as etapas lead_novo e fechamento ativas e ao menos um contato (Bom dia, spec 093: sem isso, fonte sem dados).
func FunilTemDados(ctx context.Context, b Banco, tenant pgtype.UUID) (bool, error) {
	t, err := db.New(b).FunilTemDados(ctx, tenant)
	if err != nil {
		return false, fmt.Errorf("existência de dados (%s): %w", "FunilTemDados", err)
	}
	return t.Bool, nil
}
