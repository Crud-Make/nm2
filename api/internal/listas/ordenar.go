package listas

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
)

// Ordenar grava a nova ordem da lista: a posição de cada id em ids. Id de outro tenant ou de outra lista é ignorado.
func Ordenar(ctx context.Context, b Banco, tenant pgtype.UUID, tipo string, ids []pgtype.UUID) error {
	if _, ok := padroes[tipo]; !ok {
		return ErrNaoEncontrado
	}
	if len(ids) == 0 || len(ids) > 500 {
		return ErrInvalido
	}
	if _, err := b.Exec(ctx, `UPDATE listas_opcoes o SET ordem = t.pos
		FROM unnest($3::uuid[]) WITH ORDINALITY AS t(id, pos)
		WHERE o.tenant_id = $1 AND o.tipo = $2 AND o.id = t.id`, tenant, tipo, ids); err != nil {
		return fmt.Errorf("ordenar %s: %w", tipo, err)
	}
	return nil
}
