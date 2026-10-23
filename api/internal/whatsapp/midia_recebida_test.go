package whatsapp

import "testing"

// Spec 005, cenário 17: a mídia recebida fica "baixando" e o download entra na fila, uma vez só mesmo com reentrega.
func TestProcessar_MidiaRecebidaEnfileiraDownload(t *testing.T) {
	c := novoCenario(t)
	v := valorMensagem(c.numero, msg{waID: "5511999990001", wamid: "wamid.m1", ts: 1000, tipo: "document"})
	v["messages"].([]map[string]any)[0]["document"] = map[string]any{
		"id": "media-123", "mime_type": "application/pdf", "filename": "contrato.pdf", "caption": "segue",
	}
	corpo := corpoMeta(t, v)
	c.processarCorpo(t, corpo)
	c.processarCorpo(t, corpo)

	var estado, idMeta, nome, legenda string
	var jobs int
	err := c.pool.QueryRow(t.Context(), `
		SELECT md.estado, md.id_meta, md.nome_arquivo, md.legenda,
		       (SELECT count(*) FROM river_job j WHERE j.kind = 'midia.baixar' AND j.args->>'mensagem_id' = m.id::text)
		FROM mensagens m JOIN midias md ON md.tenant_id = m.tenant_id AND md.mensagem_id = m.id
		JOIN canais_whatsapp ca ON ca.tenant_id = m.tenant_id
		WHERE ca.phone_number_id = $1 AND m.id_externo = 'wamid.m1'`, c.numero).Scan(&estado, &idMeta, &nome, &legenda, &jobs)
	if err != nil {
		t.Fatal(err)
	}
	if estado != "baixando" || idMeta != "media-123" || nome != "contrato.pdf" || legenda != "segue" || jobs != 1 {
		t.Fatalf("mídia = %s %s %s %s, jobs %d", estado, idMeta, nome, legenda, jobs)
	}
}
