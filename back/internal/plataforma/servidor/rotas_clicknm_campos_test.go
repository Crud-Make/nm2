package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// Configuração dos campos personalizados do ClickNM (spec 055-C, parte C1), como o back/cmd/nm/rotas_clicknm_campos.go;
// o campo ou a lista do B dá 404 antes de ler o corpo.
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return tarefa.RotasClickNMCampos(b.usuarios.Validador(), b.pool)
	})
	fabricas["/v1/clicknm/campos/{id}"] = campoDoB
	fabricas["/v1/clicknm/campos/{id}/restaurar"] = campoDoB
	fabricas["/v1/clicknm/listas/{id}/campos"] = listaClickNMDoB
	// o {campoId} recebe o mesmo id: a lista do B já dá 404
	fabricas["/v1/clicknm/listas/{id}/campos/{campoId}"] = listaClickNMDoB
}

func campoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id)
	INSERT INTO campos (tenant_id, nome, tipo) SELECT id, 'Campo B', 'texto' FROM t RETURNING id`)
}
