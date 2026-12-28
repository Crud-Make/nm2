package whatsapp

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Montam corpos no formato do webhook messages (docs/referencia/meta/whatsapp/webhook-messages.md).

type msg struct {
	waID, nome, wamid, tipo, texto string
	ts                             int64
}

type st struct {
	wamid, status string
	ts            int64
	erro          int
}

func corpoMeta(t *testing.T, valores ...map[string]any) string {
	t.Helper()
	var changes []map[string]any
	for _, v := range valores {
		changes = append(changes, map[string]any{"field": "messages", "value": v})
	}
	corpo, err := json.Marshal(map[string]any{
		"object": "whatsapp_business_account",
		"entry":  []map[string]any{{"id": "waba", "changes": changes}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(corpo)
}

func valorMensagem(numero string, m msg) map[string]any {
	tipo := m.tipo
	if tipo == "" {
		tipo = "text"
	}
	mensagem := map[string]any{"from": m.waID, "id": m.wamid, "timestamp": fmt.Sprint(m.ts), "type": tipo}
	switch tipo {
	case "text":
		mensagem["text"] = map[string]any{"body": m.texto}
	case "button":
		mensagem["button"] = map[string]any{"payload": m.texto, "text": m.texto}
	case "unsupported":
		mensagem["unsupported"] = map[string]any{"type": "edit"}
	}
	return map[string]any{
		"messaging_product": "whatsapp",
		"metadata":          map[string]any{"display_phone_number": "5511900000000", "phone_number_id": numero},
		"contacts":          []map[string]any{{"profile": map[string]any{"name": m.nome}, "wa_id": m.waID}},
		"messages":          []map[string]any{mensagem},
	}
}

func valorStatus(numero string, s st) map[string]any {
	status := map[string]any{"id": s.wamid, "status": s.status, "timestamp": fmt.Sprint(s.ts), "recipient_id": "5511988887777"}
	if s.erro != 0 {
		status["errors"] = []map[string]any{{"code": s.erro, "title": "falhou"}}
	}
	return map[string]any{
		"messaging_product": "whatsapp",
		"metadata":          map[string]any{"phone_number_id": numero},
		"statuses":          []map[string]any{status},
	}
}

func (c cenario) gravarWebhook(t *testing.T, corpo string) string {
	t.Helper()
	var id string
	err := c.pool.QueryRow(t.Context(), `
		INSERT INTO webhooks_whatsapp (tenant_id, canal_id, corpo)
		SELECT tenant_id, id, $2 FROM canais_whatsapp WHERE phone_number_id = $1
		RETURNING id::text`, c.numero, []byte(corpo)).Scan(&id)
	if err != nil {
		t.Fatalf("gravar webhook: %v", err)
	}
	return id
}

func (c cenario) processarCorpo(t *testing.T, corpo string) string {
	t.Helper()
	id := c.gravarWebhook(t, corpo)
	if err := processar(t.Context(), c.pool, c.fila, id); err != nil {
		t.Fatalf("processar: %v", err)
	}
	return id
}

type estado struct {
	contatos, conversas, mensagens, naoLidas int
	previa                                   string
	ultima                                   int64 // unix: time.Time não se compara com ==
}

// estadoDe resume o que existe no escritório deste canal para um cliente (wa_id).
func (c cenario) estadoDe(t *testing.T, waID string) estado {
	t.Helper()
	var e estado
	var ultima pgtype.Timestamptz
	err := c.pool.QueryRow(t.Context(), `
		SELECT count(DISTINCT ct.id), count(DISTINCT cv.id), count(m.id),
		       coalesce(max(cv.nao_lidas), 0), coalesce(max(cv.previa), ''), max(cv.ultima_mensagem_em)
		FROM canais_whatsapp ca
		JOIN contatos ct ON ct.tenant_id = ca.tenant_id AND ct.canal = 'whatsapp' AND ct.id_externo = $2
		LEFT JOIN conversas cv ON cv.contato_id = ct.id
		LEFT JOIN mensagens m ON m.conversa_id = cv.id
		WHERE ca.phone_number_id = $1`, c.numero, waID).
		Scan(&e.contatos, &e.conversas, &e.mensagens, &e.naoLidas, &e.previa, &ultima)
	if err != nil {
		t.Fatal(err)
	}
	if ultima.Valid {
		e.ultima = ultima.Time.Unix()
	}
	return e
}

func (c cenario) mensagem(t *testing.T, wamid string) (tipo, status string) {
	t.Helper()
	err := c.pool.QueryRow(t.Context(), `
		SELECT m.tipo, m.status FROM mensagens m
		JOIN canais_whatsapp ca ON ca.tenant_id = m.tenant_id
		WHERE ca.phone_number_id = $1 AND m.id_externo = $2`, c.numero, wamid).Scan(&tipo, &status)
	if err != nil {
		t.Fatalf("mensagem %s: %v", wamid, err)
	}
	return tipo, status
}
