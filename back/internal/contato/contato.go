// Package contato guarda quem conversa com o escritório, um contato por canal.
package contato

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/contato/internal/db"
)

// Dados identificam o contato no canal; o nome é só o que o canal informou.
type Dados struct {
	TenantID  pgtype.UUID
	Canal     string
	IDExterno string
	Nome      string
}

// Garantir é idempotente: o mesmo cliente no mesmo canal devolve sempre o mesmo contato.
func Garantir(ctx context.Context, tx pgx.Tx, c Dados) (pgtype.UUID, error) {
	id, err := db.New(tx).Garantir(ctx, db.GarantirParams{
		TenantID:  c.TenantID,
		Canal:     c.Canal,
		IDExterno: c.IDExterno,
		Nome:      c.Nome,
	})
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("garantir contato: %w", err)
	}
	return id, nil
}
