package automacao

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/automacao/internal/db"
)

// Apagar tira a regra e o histórico dela (cascade); o motor deixa de achá-la na hora.
func (m *Modulo) Apagar(ctx context.Context, tenantID, id pgtype.UUID) error {
	n, err := db.New(m.pool).ApagarRegra(ctx, db.ApagarRegraParams{TenantID: tenantID, ID: id})
	if err != nil {
		return fmt.Errorf("apagar regra: %w", err)
	}
	if n == 0 {
		return ErrNaoEncontrada
	}
	return nil
}
