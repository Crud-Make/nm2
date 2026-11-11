package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Fábricas da Produção Jurídica (spec 034-A): modelo e documento de um escritório B novo.

func modeloProducaoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id)
		INSERT INTO modelos_producao (tenant_id, tipo, categoria, nome, conteudo)
		SELECT id, 'peticao', 'c', 'modelo B', '' FROM t RETURNING id`)
}

func documentoProducaoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id)
		INSERT INTO documentos_producao (tenant_id, tipo, nome, conteudo)
		SELECT id, 'peticao', 'documento B', '' FROM t RETURNING id`)
}
