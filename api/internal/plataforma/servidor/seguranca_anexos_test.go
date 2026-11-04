package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Spec 031-D: listar e enviar na pasta do B, baixar, renomear e apagar anexo do B dão 404 antes de ler o corpo.
func init() {
	fabricas["/v1/clientes/{id}/anexos"] = clienteDoB
	fabricas["/v1/anexos-cliente/{id}"] = anexoDoB
	fabricas["/v1/anexos-cliente/{id}/arquivo"] = anexoDoB
}

func anexoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
		c AS (INSERT INTO clientes (tenant_id, nome, area) SELECT id, 'pasta B', 'civel' FROM t RETURNING tenant_id, id),
		m AS (INSERT INTO midias (tenant_id, mime, tamanho, sha256, estado)
		      SELECT id, 'application/pdf', 1, 'x', 'disponivel' FROM t RETURNING tenant_id, id)
		INSERT INTO anexos_cliente (tenant_id, cliente_id, nome, midia_id)
		SELECT c.tenant_id, c.id, 'anexo B.pdf', m.id FROM c, m RETURNING id`)
}
