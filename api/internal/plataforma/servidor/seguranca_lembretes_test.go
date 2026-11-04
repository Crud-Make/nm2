package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// lembreteDoB cria um lembrete num escritório novo; o PATCH do status pela sessão do A dá 404 (spec 049-C, item 16).
func lembreteDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
		u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		      SELECT id, uuidv7()::text || '@b.local', 'B', 'admin', 'x' FROM t RETURNING tenant_id, id)
		INSERT INTO lembretes (tenant_id, para_usuario_id, criado_por, mensagem)
		SELECT tenant_id, id, id, 'lembrete B' FROM u RETURNING id`)
}
