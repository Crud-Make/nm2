package reuniaovenda

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
)

// Listar devolve as reuniões do contato do tenant, mais recentes primeiro; contato de outro tenant é ErrNaoEncontrada.
func Listar(ctx context.Context, b Banco, tenant, contato pgtype.UUID) ([]Reuniao, error) {
	var existe bool
	if err := b.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM contatos WHERE tenant_id = $1 AND id = $2)`,
		tenant, contato).Scan(&existe); err != nil {
		return nil, fmt.Errorf("conferir contato: %w", err)
	}
	if !existe {
		return nil, ErrNaoEncontrada
	}
	rows, err := b.Query(ctx, `SELECT `+colunas+` FROM reunioes_venda WHERE tenant_id = $1 AND contato_id = $2
		ORDER BY criado_em DESC LIMIT 200`, tenant, contato)
	if err != nil {
		return nil, fmt.Errorf("listar reuniões de venda: %w", err)
	}
	defer rows.Close()
	out := []Reuniao{}
	for rows.Next() {
		r, err := ler(rows)
		if err != nil {
			return nil, fmt.Errorf("ler reunião de venda: %w", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Ver devolve uma reunião do tenant.
func Ver(ctx context.Context, b Banco, tenant, id pgtype.UUID) (Reuniao, error) {
	return buscar(ctx, b, tenant, id, "")
}
