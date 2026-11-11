package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// tarefaDoB cria tenant e tarefa do escritório B (spec 045-A).
func tarefaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id)
		INSERT INTO tarefas (tenant_id, descricao, prioridade, origem) SELECT id, 'tarefa B', 'media', 'pessoa' FROM t RETURNING id`)
}
