package automacao

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/automacao/internal/db"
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
	return regras, m.comNomes(ctx, tenantID, regras)
}

// comNomes põe o nome de quem alterou cada regra, numa consulta só ao módulo usuario.
func (m *Modulo) comNomes(ctx context.Context, tenantID pgtype.UUID, regras []Regra) error {
	var ids []pgtype.UUID
	for _, r := range regras {
		if r.AlteradaPorID.Valid {
			ids = append(ids, r.AlteradaPorID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	nomes, err := m.nomes(ctx, tenantID, ids)
	if err != nil {
		return fmt.Errorf("nomes de quem alterou: %w", err)
	}
	for i := range regras {
		regras[i].AlteradaPor = nomes[regras[i].AlteradaPorID]
	}
	return nil
}

// Ver devolve uma regra do escritório; de outro escritório é ErrNaoEncontrada.
func (m *Modulo) Ver(ctx context.Context, tenantID, id pgtype.UUID) (Regra, error) {
	r, err := ver(ctx, db.New(m.pool), tenantID, id)
	if err != nil {
		return Regra{}, err
	}
	regras := []Regra{r}
	err = m.comNomes(ctx, tenantID, regras)
	return regras[0], err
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
