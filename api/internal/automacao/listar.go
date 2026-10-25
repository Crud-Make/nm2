package automacao

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/automacao/internal/db"
)

// Listar devolve as regras do escritório, a mais antiga primeiro.
func (m *Modulo) Listar(ctx context.Context, tenantID pgtype.UUID) ([]Regra, error) {
	linhas, err := db.New(m.pool).ListarRegras(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("listar regras: %w", err)
	}
	regras := make([]Regra, len(linhas))
	for i, l := range linhas {
		if regras[i], err = regraDe(db.RegraRow(l)); err != nil {
			return nil, err
		}
	}
	return regras, nil
}

// Ver devolve uma regra do escritório; de outro escritório é ErrNaoEncontrada.
func (m *Modulo) Ver(ctx context.Context, tenantID, id pgtype.UUID) (Regra, error) {
	return ver(ctx, db.New(m.pool), tenantID, id)
}

func ver(ctx context.Context, q *db.Queries, tenantID, id pgtype.UUID) (Regra, error) {
	r, err := q.Regra(ctx, db.RegraParams{TenantID: tenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return Regra{}, ErrNaoEncontrada
	}
	if err != nil {
		return Regra{}, fmt.Errorf("ler regra: %w", err)
	}
	return regraDe(r)
}
