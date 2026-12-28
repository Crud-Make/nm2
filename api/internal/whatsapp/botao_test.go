package whatsapp

import (
	"encoding/json"
	"testing"
)

// Spec 008, item 1a: o toque chega nos formatos de webhooks/reference/messages/button e /interactive.
func TestMensagemMeta_ToqueContaComoTexto(t *testing.T) {
	casos := []struct{ nome, bruta, texto, previa string }{
		{"botão do template", `{"type":"button","button":{"payload":"Parar promoções","text":"Parar promoções"}}`, "Parar promoções", "Parar promoções"},
		{"botão de resposta", `{"type":"interactive","interactive":{"type":"button_reply","button_reply":{"id":"1","title":"Quero falar"}}}`, "Quero falar", "Quero falar"},
		{"item de lista", `{"type":"interactive","interactive":{"type":"list_reply","list_reply":{"id":"1","title":"Família","description":"x"}}}`, "Família", "Família"},
		{"produto não tem rótulo", `{"type":"interactive","interactive":{"type":"product","product":{}}}`, "", mensagemMeta{Type: "interactive"}.previa()},
		{"texto segue igual", `{"type":"text","text":{"body":"Olá"}}`, "Olá", "Olá"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			var m mensagemMeta
			if err := json.Unmarshal([]byte(c.bruta), &m); err != nil {
				t.Fatal(err)
			}
			if m.texto() != c.texto || m.previa() != c.previa {
				t.Errorf("texto = %q, prévia = %q; quero %q e %q", m.texto(), m.previa(), c.texto, c.previa)
			}
		})
	}
}

// O botão "Parar promoções" bloqueia o contato e a caixa mostra o que ele tocou; outro botão só aparece na prévia.
func TestProcessar_BotaoDeParar(t *testing.T) {
	for rotulo, bloqueia := range map[string]bool{"Parar promoções": true, "Falar com advogado": false} {
		t.Run(rotulo, func(t *testing.T) {
			c := novoCenario(t)
			c.processarCorpo(t, corpoMeta(t, valorMensagem(c.numero, msg{waID: "5511900000001", wamid: "wamid.1", ts: 1000, tipo: "button", texto: rotulo})))
			if e := c.estadoDe(t, "5511900000001"); e.previa != rotulo {
				t.Errorf("prévia = %q, quero %q", e.previa, rotulo)
			}
			var bloqueado bool
			err := c.pool.QueryRow(t.Context(), `SELECT bloqueado_em IS NOT NULL FROM contatos ct
				JOIN canais_whatsapp cw USING (tenant_id) WHERE cw.phone_number_id = $1 AND ct.id_externo = '5511900000001'`, c.numero).Scan(&bloqueado)
			if err != nil || bloqueado != bloqueia {
				t.Errorf("bloqueado = %v (%v), quero %v", bloqueado, err, bloqueia)
			}
		})
	}
}
