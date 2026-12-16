package controladoria

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// PendenciaAberta é uma pendência ainda não resolvida de alguma pasta do escritório.
type PendenciaAberta struct {
	ClienteID pgtype.UUID
	Tipo      string
	Descricao string
}

// shortcut: SQL direto porque o sqlc não está na máquina; vira query em queries.sql na próxima geração.
const sqlPendenciasAbertas = `SELECT cliente_id, tipo, descricao FROM pendencias_cliente
WHERE tenant_id = $1 AND resolvida_em IS NULL ORDER BY criado_em LIMIT $2`

// PendenciasAbertas lista as pendências abertas do tenant, a mais antiga primeiro (rodada do Caco, spec 078).
func PendenciasAbertas(ctx context.Context, b Banco, tenant pgtype.UUID, limite int) ([]PendenciaAberta, error) {
	linhas, err := b.Query(ctx, sqlPendenciasAbertas, tenant, limite)
	if err != nil {
		return nil, fmt.Errorf("listar pendências abertas: %w", err)
	}
	ps, err := pgx.CollectRows(linhas, pgx.RowToStructByPos[PendenciaAberta])
	if err != nil {
		return nil, fmt.Errorf("ler pendências abertas: %w", err)
	}
	return ps, nil
}
