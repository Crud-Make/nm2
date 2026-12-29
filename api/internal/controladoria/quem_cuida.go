package controladoria

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// QuemCuida devolve o advogado e o estagiário da pasta de cada cliente dado (spec 111, item 2); sem nenhum, fica de fora.
func QuemCuida(ctx context.Context, b Banco, tenant pgtype.UUID, clientes []pgtype.UUID) (map[pgtype.UUID][]pgtype.UUID, error) {
	linhas, err := b.Query(ctx, `SELECT id, advogado_id, estagiario_id FROM clientes WHERE tenant_id = $1 AND id = ANY($2::uuid[])`, tenant, clientes)
	if err != nil {
		return nil, fmt.Errorf("quem cuida das pastas: %w", err)
	}
	out := map[pgtype.UUID][]pgtype.UUID{}
	var id, advogado, estagiario pgtype.UUID
	_, err = pgx.ForEachRow(linhas, []any{&id, &advogado, &estagiario}, func() error {
		for _, p := range []pgtype.UUID{advogado, estagiario} {
			if p.Valid {
				out[id] = append(out[id], p)
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("quem cuida das pastas: %w", err)
	}
	return out, nil
}
