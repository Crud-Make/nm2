// Package contato guarda quem conversa com o escritório, um contato por canal.
package contato

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/contato/internal/db"
)

// Dados identificam o contato no canal; o nome é só o que o canal informou.
type Dados struct {
	TenantID  pgtype.UUID
	Canal     string
	IDExterno string
	Nome      string
	// DaMeta: o número veio do webhook da Meta; é ele que fica guardado, porque é para ele que se envia.
	DaMeta bool
}

// Garantir é idempotente: o mesmo cliente no mesmo canal devolve sempre o mesmo contato, venha o celular com o 9 ou sem.
func Garantir(ctx context.Context, tx pgx.Tx, c Dados) (pgtype.UUID, error) {
	q := db.New(tx)
	if outra := outraForma(c.IDExterno); c.Canal == "whatsapp" && outra != "" {
		id, err := garantirPelaOutraForma(ctx, q, c, outra)
		if !errors.Is(err, pgx.ErrNoRows) {
			return id, err
		}
	}
	id, err := q.Garantir(ctx, db.GarantirParams{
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

// garantirPelaOutraForma dá pgx.ErrNoRows quando não há contato só com a outra forma: vale a exata, achada ou criada.
func garantirPelaOutraForma(ctx context.Context, q *db.Queries, c Dados, outra string) (pgtype.UUID, error) {
	if err := q.TravarNumero(ctx, db.TravarNumeroParams{TenantID: c.TenantID, Numero: ComNonoDigito(c.IDExterno)}); err != nil {
		return pgtype.UUID{}, fmt.Errorf("travar número do contato: %w", err)
	}
	id, err := q.GarantirPelaOutraForma(ctx, db.GarantirPelaOutraFormaParams{
		TenantID: c.TenantID, IDExterno: c.IDExterno, OutraForma: outra, DaMeta: c.DaMeta, Nome: c.Nome,
	})
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("garantir contato pela outra forma do número: %w", err)
	}
	return id, nil
}
