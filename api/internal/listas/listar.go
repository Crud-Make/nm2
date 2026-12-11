package listas

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
)

// Listar devolve todas as opções da lista (ligadas e desligadas) em ordem; na primeira leitura grava as padrão.
func Listar(ctx context.Context, b Banco, tenant pgtype.UUID, tipo string) ([]Opcao, error) {
	ps, ok := padroes[tipo]
	if !ok {
		return nil, ErrNaoEncontrado
	}
	chaves, rotulos := make([]string, len(ps)), make([]string, len(ps))
	for i, p := range ps {
		chaves[i], rotulos[i] = p.chave, p.rotulo
	}
	if _, err := b.Exec(ctx, `INSERT INTO listas_opcoes (tenant_id, tipo, chave, rotulo, ordem)
		SELECT $1, $2, c, r, o::int FROM unnest($3::text[], $4::text[]) WITH ORDINALITY AS t(c, r, o)
		WHERE NOT EXISTS (SELECT 1 FROM listas_opcoes WHERE tenant_id = $1 AND tipo = $2)
		ON CONFLICT DO NOTHING`, tenant, tipo, chaves, rotulos); err != nil {
		return nil, fmt.Errorf("semear lista %s: %w", tipo, err)
	}
	rows, err := b.Query(ctx, `SELECT `+colunas+` FROM listas_opcoes WHERE tenant_id = $1 AND tipo = $2
		ORDER BY ordem, rotulo LIMIT 500`, tenant, tipo)
	if err != nil {
		return nil, fmt.Errorf("listar %s: %w", tipo, err)
	}
	defer rows.Close()
	out := []Opcao{}
	for rows.Next() {
		o, err := ler(rows)
		if err != nil {
			return nil, fmt.Errorf("ler opção: %w", err)
		}
		out = append(out, o)
	}
	return out, rows.Err()
}
