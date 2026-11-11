package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// Discussão do painel (spec 055-I2), como o back/cmd/nm/rotas_clicknm_paineis_comentarios.go; o painel ou o
// comentário do B dá 404.
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return tarefa.RotasClickNMPaineisComentarios(b.usuarios.Validador(), b.pool, tarefa.Donos{Nomes: b.usuarios.Nomes})
	})
	fabricas["/v1/clicknm/visualizacoes/{id}/comentarios"] = painelDoB
	fabricas["/v1/clicknm/comentarios-painel/{id}"] = comentarioDoPainelDoB
}

func comentarioDoPainelDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
	v AS (INSERT INTO visualizacoes (tenant_id, tipo, nome) SELECT id, 'painel', 'Painel B' FROM t RETURNING tenant_id, id)
	INSERT INTO visualizacoes_comentarios (tenant_id, visualizacao_id, texto) SELECT tenant_id, id, 'oi' FROM v RETURNING id`)
}
