package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// agenteCriadoDoB cria num escritório novo um agente criado e devolve o id dele (spec 029).
func agenteCriadoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id)
		INSERT INTO agentes (tenant_id, papel, nome, assunto, exemplos)
		SELECT id, 'criado', 'Agente B', 'assunto', '{a,b,c}' FROM t RETURNING id`)
}
