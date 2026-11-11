package conversa

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
)

// EntradaDepois diz se o cliente escreveu depois do instante: a resposta que o turno pensou ficou velha (spec 018, cenário 6).
func EntradaDepois(ctx context.Context, b Banco, tenant, conversa pgtype.UUID, instante time.Time) (bool, error) {
	existe, err := db.New(b).ExisteEntradaDepois(ctx, db.ExisteEntradaDepoisParams{
		TenantID: tenant, ConversaID: conversa, Instante: pgtype.Timestamptz{Time: instante, Valid: true},
	})
	if err != nil {
		return false, fmt.Errorf("entrada depois: %w", err)
	}
	return existe, nil
}
