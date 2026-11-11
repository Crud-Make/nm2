package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// Visualizações do ClickNM (spec 055-D), como o back/cmd/nm/rotas_clicknm_visualizacoes.go; a do B dá 404 antes de
// ler o corpo.
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return tarefa.RotasClickNMVisualizacoes(b.usuarios.Validador(), b.pool, tarefa.Donos{Nomes: b.usuarios.Nomes})
	})
	fabricas["/v1/clicknm/visualizacoes/{id}"] = visualizacaoDoB
}

func visualizacaoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id)
	INSERT INTO visualizacoes (tenant_id, tipo, nome) SELECT id, 'lista', 'Visualização B' FROM t RETURNING id`)
}
