package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// conteudoDoB cria tenant e conteúdo de marketing do escritório B (spec 037-B).
func conteudoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id)
		INSERT INTO conteudos_marketing (tenant_id, titulo, situacao) SELECT id, 'conteúdo B', 'aguardando_revisao' FROM t RETURNING id`)
}
