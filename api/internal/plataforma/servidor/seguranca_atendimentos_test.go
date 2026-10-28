package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// atendimentoDoB grava num escritório novo um turno do agente sobre a mensagem recebida e devolve o id dele.
func atendimentoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	conversa, mensagem := recebidaDoB(t, pool)
	var id string
	err := pool.QueryRow(t.Context(), `INSERT INTO turnos_agente (tenant_id, conversa_id, mensagem_gatilho_id)
		SELECT tenant_id, id, $2 FROM conversas WHERE id = $1 RETURNING id::text`, conversa, mensagem).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}
