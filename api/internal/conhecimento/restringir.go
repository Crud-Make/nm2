package conhecimento

import (
	"context"
	"errors"
	"fmt"
	"slices"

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

// Areas é a lista fixa de áreas do escritório (CHECK da migration 0224).
var Areas = []string{"juridico", "comercial", "marketing", "financeiro", "atendimento"}

// AreasValidas diz se todas estão na lista fixa.
func AreasValidas(areas []string) bool {
	for _, a := range areas {
		if !slices.Contains(Areas, a) {
			return false
		}
	}
	return true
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
