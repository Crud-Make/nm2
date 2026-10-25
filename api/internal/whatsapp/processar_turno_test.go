package whatsapp

import "testing"

// Spec 018, cenários 1 e 2: a mensagem nova pede o turno do agente na mesma transação; a rajada vai num job só.
func TestProcessar_PedeUmTurnoPelaRajada(t *testing.T) {
	c := novoCenario(t)
	c.processarCorpo(t, corpoMeta(t,
		valorMensagem(c.numero, msg{waID: "5511999990009", wamid: "wamid.t1", ts: 1000, texto: "oi"}),
		valorMensagem(c.numero, msg{waID: "5511999990009", wamid: "wamid.t2", ts: 1001, texto: "preciso de ajuda"}),
	))
	var jobs int
	err := c.pool.QueryRow(t.Context(), `SELECT count(*) FROM river_job j
		JOIN canais_whatsapp cw ON cw.tenant_id::text = j.args->>'tenant_id'
		WHERE j.kind = 'agente.turno' AND j.state = 'scheduled' AND cw.phone_number_id = $1`, c.numero).Scan(&jobs)
	if err != nil || jobs != 1 {
		t.Errorf("turnos agendados = %d, %v; quero 1", jobs, err)
	}
}
