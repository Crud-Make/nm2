package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Spec 031-C parte 2: barema e item do barema de pasta do B dão 404 igual ao inexistente, antes de ler o corpo.
// Fica fora do mapa em seguranca_tenant_test.go porque aquele arquivo está no limite de linhas.
func init() {
	fabricas["/v1/clientes/{id}/barema"] = clienteDoB
	fabricas["/v1/itens-barema/{id}"] = itemBaremaClienteDoB
}

func itemBaremaClienteDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
		c AS (INSERT INTO clientes (tenant_id, nome, area) SELECT id, 'pasta B', 'civel' FROM t RETURNING tenant_id, id)
		INSERT INTO itens_barema (tenant_id, cliente_id, modelo_nome, rotulo, ordem)
		SELECT tenant_id, id, 'modelo B', 'RG', 1 FROM c RETURNING id`)
}
