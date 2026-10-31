package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// propostaDoB cria tenant, cliente e proposta aberta do escritório B (spec 044, teste que prova).
func propostaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
		c AS (INSERT INTO clientes (tenant_id, nome) SELECT id, 'cliente B' FROM t RETURNING id, tenant_id)
		INSERT INTO propostas (tenant_id, regra, fato_id, cliente_id, ferramenta, motivo)
		SELECT c.tenant_id, 'prazo_vencendo', uuidv7(), c.id, 'avisar_prazo_vencendo', 'motivo B' FROM c RETURNING id`)
}
