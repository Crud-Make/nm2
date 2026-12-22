package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/painel"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Quadro de informes, ranking da semana e pendências por pessoa (spec 088, 095 e 096, decisão 020); alterar ou encerrar o informe do B dá 404 sem
// tocar nele.
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return painel.RotasInformes(b.usuarios.Validador(), b.pool)
	})
	fabricas["/v1/informes/{id}"] = informeDoB
	fabricas["/v1/informes/{id}/encerrar"] = informeDoB
}

func informeDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id)
		INSERT INTO informes (tenant_id, texto) SELECT id, 'informe B' FROM t RETURNING id`)
}
