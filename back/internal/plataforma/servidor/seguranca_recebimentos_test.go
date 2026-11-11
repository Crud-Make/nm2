package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Spec 038-E: editar o recebimento do B dá 404 antes de ler o corpo, sem tocar no dinheiro.
func init() { fabricas["/v1/recebimentos/{id}"] = recebimentoDoB }

func recebimentoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
		c AS (INSERT INTO clientes (tenant_id, nome, area) SELECT id, 'pasta B', 'civel' FROM t RETURNING tenant_id, id)
		INSERT INTO recebimentos (tenant_id, tipo, cliente_id) SELECT tenant_id, 'administrativo', id FROM c RETURNING id`)
}
