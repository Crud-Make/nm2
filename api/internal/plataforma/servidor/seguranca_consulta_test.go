package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// consultaDoB grava num escritório novo uma consulta à equipe aberta e devolve o id dela (spec 021).
func consultaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	conversa := conversaDoB(t, pool)
	var id string
	err := pool.QueryRow(t.Context(), `INSERT INTO consultas (tenant_id, conversa_id, tipo, titulo, situacao, falta, origem)
		SELECT tenant_id, id, 'duvida', 'Consulta do B', 'situação', 'falta', 'agente' FROM conversas WHERE id = $1
		RETURNING id::text`, conversa).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}
