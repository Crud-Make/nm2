package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// ClickNM (spec 055-A1), como o api/cmd/nm/rotas_clicknm.go e rotas_clicknm_status.go; o nó ou a tarefa do B dá 404.
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return append(tarefa.RotasClickNM(b.usuarios.Validador(), b.pool), tarefa.RotasClickNMStatus(b.usuarios.Validador(), b.pool)...)
	})
	fabricas["/v1/clicknm/espacos/{id}"] = espacoClickNMDoB
	fabricas["/v1/clicknm/espacos/{id}/pastas"] = espacoClickNMDoB
	fabricas["/v1/clicknm/pastas/{id}"] = pastaClickNMDoB
	fabricas["/v1/clicknm/listas/{id}"] = listaClickNMDoB
	fabricas["/v1/clicknm/listas/{id}/tarefas"] = listaClickNMDoB
	// o gate do tenant põe "listas" no {donoTipo} (seguranca_tenant_test.go): a lista do B
	fabricas["/v1/clicknm/{donoTipo}/{id}/status"] = listaClickNMDoB
	fabricas["/v1/clicknm/tarefas/{id}/lugar"] = tarefaDoB
}

const espacoDoBSQL = `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
	e AS (INSERT INTO espacos (tenant_id, nome, ordem) SELECT id, 'Espaço B', 'a0' FROM t RETURNING tenant_id, id)`

func espacoClickNMDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, espacoDoBSQL+` SELECT id FROM e`)
}

func pastaClickNMDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, espacoDoBSQL+`
	INSERT INTO pastas (tenant_id, espaco_id, nome, ordem) SELECT tenant_id, id, 'Pasta B', 'a0' FROM e RETURNING id`)
}

func listaClickNMDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, espacoDoBSQL+`
	INSERT INTO listas (tenant_id, espaco_id, nome, ordem) SELECT tenant_id, id, 'Lista B', 'a0' FROM e RETURNING id`)
}
