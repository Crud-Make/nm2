package instagram

import "testing"

// Spec 005, cenário 17: o anexo do Direct fica "baixando" com a payload.url; o eco da própria conta não cria mídia.
func TestProcessar_AnexoRecebidoEnfileiraDownload(t *testing.T) {
	c := novoCenario(t)
	anexo := map[string]any{"attachments": []map[string]any{{"type": "image", "payload": map[string]any{"url": "https://cdn.exemplo.invalid/a.jpg"}}}}
	c.processarCorpo(t, corpoIG(t, c.conta,
		ev("igsid-1", c.conta, 1000, msgIG("mid.foto", "", anexo)),
		ev(c.conta, "igsid-1", 1001, msgIG("mid.eco", "", map[string]any{"is_echo": true, "attachments": anexo["attachments"]})),
	))

	tenant := "(SELECT tenant_id FROM canais_instagram WHERE ig_conta_id = $1)"
	if n := c.contar(t, `SELECT count(*) FROM midias md JOIN mensagens m ON m.id = md.mensagem_id
		WHERE md.tenant_id = `+tenant+` AND m.id_externo = 'mid.foto' AND md.estado = 'baixando'
		AND md.id_meta = 'https://cdn.exemplo.invalid/a.jpg'`, c.conta); n != 1 {
		t.Fatalf("mídias baixando da mensagem recebida = %d, quero 1", n)
	}
	if n := c.contar(t, `SELECT count(*) FROM midias WHERE tenant_id = `+tenant, c.conta); n != 1 {
		t.Fatalf("mídias no tenant = %d, quero 1 (o eco não cria)", n)
	}
	if n := c.contar(t, `SELECT count(*) FROM river_job WHERE kind = 'midia.baixar' AND args->>'tenant_id' = `+tenant+`::text`, c.conta); n != 1 {
		t.Fatalf("jobs de download = %d, quero 1", n)
	}
}
