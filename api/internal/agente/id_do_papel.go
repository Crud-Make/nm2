package agente

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
)

// DBTX aceita o pool ou a transação de quem chama.
type DBTX = db.DBTX

// IDDoPapel dá o id do agente do papel no tenant, para outro módulo guardar a ligação sem ler a tabela agentes
// (decisão 003; a base de conhecimento da spec 022 usa). Papel que o tenant não tem é ErrPapelInvalido.
func IDDoPapel(ctx context.Context, d DBTX, tenant pgtype.UUID, papel string) (pgtype.UUID, error) {
	id, err := db.New(d).IDDoPapel(ctx, db.IDDoPapelParams{TenantID: tenant, Papel: papel})
	if errors.Is(err, pgx.ErrNoRows) {
		return id, ErrPapelInvalido
	}
	if err != nil {
		return id, fmt.Errorf("ler agente do papel: %w", err)
	}
	return id, nil
}
