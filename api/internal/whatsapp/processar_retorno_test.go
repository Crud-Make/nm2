package whatsapp

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Spec 028, cenário 10: o "PARAR" do cliente bloqueia o contato e cancela o retorno na mesma transação, com o motivo.
func TestProcessar_OptOutCancelaORetorno(t *testing.T) {
	c := novoCenario(t)
	c.processarCorpo(t, corpoMeta(t, valorMensagem(c.numero, msg{waID: "5511999990801", wamid: "wamid.r1", ts: 1000, texto: "oi"})))
	var tenant, conv pgtype.UUID
	err := c.pool.QueryRow(t.Context(), `SELECT cv.tenant_id, cv.id FROM conversas cv JOIN contatos ct ON ct.id = cv.contato_id
		WHERE ct.id_externo = '5511999990801' AND cv.tenant_id = (SELECT tenant_id FROM canais_whatsapp WHERE phone_number_id = $1)`,
		c.numero).Scan(&tenant, &conv)
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.pool.Exec(t.Context(), `INSERT INTO retornos (tenant_id, conversa_id, motivo, prometido, para_quando)
		VALUES ($1, $2, 'm', 'p', now() + interval '2 days')`, tenant, conv)
	if err != nil {
		t.Fatal(err)
	}
	c.processarCorpo(t, corpoMeta(t, valorMensagem(c.numero, msg{waID: "5511999990801", wamid: "wamid.r2", ts: 1001, texto: "PARAR"})))
	var motivo string
	err = c.pool.QueryRow(t.Context(), `SELECT coalesce(motivo_cancelamento, '') FROM retornos WHERE tenant_id = $1 AND conversa_id = $2`,
		tenant, conv).Scan(&motivo)
	if err != nil || motivo != "O cliente pediu para não receber mensagens" {
		t.Errorf("motivo = %q (%v), quero o opt-out", motivo, err)
	}
}
