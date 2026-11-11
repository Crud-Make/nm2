package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// Resumo de IA do painel (spec 055-I), como o back/cmd/nm/rotas_clicknm_paineis_resumo.go, sem IA: o painel do B dá
// 404 antes de chegar nela.
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return tarefa.RotasClickNMPaineisResumo(b.usuarios.Validador(), b.pool, tarefa.Donos{Nomes: b.usuarios.Nomes}, tarefa.ResumoIA{})
	})
	fabricas["/v1/clicknm/visualizacoes/{id}/resumo"] = painelDoB
}

func painelDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id)
	INSERT INTO visualizacoes (tenant_id, tipo, nome) SELECT id, 'painel', 'Painel B' FROM t RETURNING id`)
}
