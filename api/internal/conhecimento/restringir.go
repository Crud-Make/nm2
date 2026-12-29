package conhecimento

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
)

// AlgumaSoDaDirecao diz se alguma das fontes, pelo nome que a busca devolve, é só da direção.
func AlgumaSoDaDirecao(ctx context.Context, b db.DBTX, tenant pgtype.UUID, nomes []string) (bool, error) {
	so, err := db.New(b).TemFonteSoDaDirecao(ctx, db.TemFonteSoDaDirecaoParams{TenantID: tenant, Nomes: nomes})
	if err != nil {
		return false, fmt.Errorf("conferir fontes da direção: %w", err)
	}
	return so, nil
}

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

// MarcarAreas troca as áreas da fonte (vazio: toda a equipe); não reindexa.
func (s *Servico) MarcarAreas(ctx context.Context, tenant, id pgtype.UUID, areas []string) (Fonte, error) {
	f, err := db.New(s.pool).MarcarAreas(ctx, db.MarcarAreasParams{TenantID: tenant, ID: id, Areas: areas})
	if errors.Is(err, pgx.ErrNoRows) {
		return Fonte{}, ErrNaoEncontrada
	}
	if err != nil {
		return Fonte{}, fmt.Errorf("marcar áreas da fonte: %w", err)
	}
	return deFonte(f), nil
}

// comAreas marca as áreas logo depois de criar ou enviar; o trecho só responde depois do job, então não vaza.
func (s *Servico) comAreas(ctx context.Context, tenant pgtype.UUID, f Fonte, areas []string) (Fonte, error) {
	if len(areas) == 0 {
		return f, nil
	}
	var id pgtype.UUID
	if err := id.Scan(f.ID); err != nil {
		return f, fmt.Errorf("id da fonte: %w", err)
	}
	return s.MarcarAreas(ctx, tenant, id, areas)
}
