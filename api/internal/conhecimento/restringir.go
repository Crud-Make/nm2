package conhecimento

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
)

// MarcarRestrita marca ou desmarca a fonte como só da direção; vale também para a importada e não reindexa.
func (s *Servico) MarcarRestrita(ctx context.Context, tenant, id pgtype.UUID, restrita bool) (Fonte, error) {
	f, err := db.New(s.pool).MarcarRestritaDirecao(ctx, db.MarcarRestritaDirecaoParams{TenantID: tenant, ID: id, Restrita: restrita})
	if errors.Is(err, pgx.ErrNoRows) {
		return Fonte{}, ErrNaoEncontrada
	}
	if err != nil {
		return Fonte{}, fmt.Errorf("marcar fonte restrita: %w", err)
	}
	return deFonte(f), nil
}
