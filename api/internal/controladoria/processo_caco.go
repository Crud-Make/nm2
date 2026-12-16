package controladoria

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// ProcessoDoCliente devolve o processo do CNJ citado se ele é de um contato da pasta (spec 077, item 4); CNJ vazio ou
// de outro cliente volta zero e o documento fica só na pasta.
func ProcessoDoCliente(ctx context.Context, b Transacional, tenant, cliente pgtype.UUID, cnj string) (pgtype.UUID, error) {
	digitos := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, cnj)
	var id pgtype.UUID
	if len(digitos) != 20 {
		return id, nil
	}
	err := b.QueryRow(ctx, `SELECT p.id FROM processos p JOIN clientes_contatos cc
		ON cc.tenant_id = p.tenant_id AND cc.contato_id = p.contato_id
		WHERE p.tenant_id = $1 AND cc.cliente_id = $2 AND regexp_replace(p.numero_cnj, '\D', '', 'g') = $3 LIMIT 1`,
		tenant, cliente, digitos).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, nil
	}
	if err != nil {
		return id, fmt.Errorf("processo do cliente: %w", err)
	}
	return id, nil
}
