package whatsapp

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente"
)

// Spec 018, cenários 1 e 2: com o Atendimento ligado, a mensagem nova pede o turno na mesma transação; a rajada vai
// num job só. Desligado, nenhum job.
func TestProcessar_PedeUmTurnoPelaRajada(t *testing.T) {
	c := novoCenario(t)
	var tenant pgtype.UUID
	if err := c.pool.QueryRow(t.Context(), `SELECT tenant_id FROM canais_whatsapp WHERE phone_number_id = $1`, c.numero).Scan(&tenant); err != nil {
		t.Fatal(err)
	}
	err := pgx.BeginFunc(t.Context(), c.pool, func(tx pgx.Tx) error { return agente.GarantirPapeis(t.Context(), tx, tenant, agente.Nicho{}) })
	if err != nil {
		t.Fatal(err)
	}
	c.processarCorpo(t, corpoMeta(t, valorMensagem(c.numero, msg{waID: "5511999990009", wamid: "wamid.t0", ts: 999, texto: "desligado"})))
	if n := turnosAgendados(t, c, tenant); n != 0 {
		t.Errorf("desligado agendou %d turnos", n)
	}
	if _, err := c.pool.Exec(t.Context(), `UPDATE agentes SET ligado = true WHERE tenant_id = $1 AND papel = 'atendimento'`, tenant); err != nil {
		t.Fatal(err)
	}
	c.processarCorpo(t, corpoMeta(t,
		valorMensagem(c.numero, msg{waID: "5511999990009", wamid: "wamid.t1", ts: 1000, texto: "oi"}),
		valorMensagem(c.numero, msg{waID: "5511999990009", wamid: "wamid.t2", ts: 1001, texto: "preciso de ajuda"}),
	))
	if n := turnosAgendados(t, c, tenant); n != 1 {
		t.Errorf("turnos agendados = %d, quero 1", n)
	}
}

func turnosAgendados(t *testing.T, c cenario, tenant pgtype.UUID) int {
	t.Helper()
	var n int
	err := c.pool.QueryRow(t.Context(), `SELECT count(*) FROM river_job WHERE kind = 'agente.turno'
		AND state = 'scheduled' AND args->>'tenant_id' = $1`, tenant.String()).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n
}
