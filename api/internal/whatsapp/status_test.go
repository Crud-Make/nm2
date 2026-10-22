package whatsapp

import "testing"

// Cenários da spec 001 cobertos aqui (fatia B): 15 e 16.

// comSaida cria uma conversa e uma mensagem enviada por nós, com o status inicial dado.
func (c cenario) comSaida(t *testing.T, wamid string) {
	t.Helper()
	c.processarCorpo(t, notificacao(t, valorMensagem(c.numero, msg{waID: "5511999990001", wamid: "wamid.entrada", ts: 1000, texto: "oi"})))
	_, err := c.pool.Exec(t.Context(), `
		INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em)
		SELECT cv.tenant_id, cv.id, 'whatsapp', $2, 'saida', 'text', '{}', 'enviada', now()
		FROM conversas cv JOIN canais_whatsapp ca ON ca.tenant_id = cv.tenant_id
		WHERE ca.phone_number_id = $1`, c.numero, wamid)
	if err != nil {
		t.Fatal(err)
	}
}

func TestStatus(t *testing.T) {
	casos := []struct {
		nome      string
		sequencia []string
		final     string
	}{
		{"avança até lida", []string{"delivered", "read"}, "lida"},
		{"entregue atrasado não volta", []string{"read", "delivered"}, "lida"},
		{"lida sem entregue", []string{"read"}, "lida"},
		{"falha é final", []string{"failed", "delivered", "read"}, "falhou"},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			c := novoCenario(t)
			c.comSaida(t, "wamid.saida")
			for i, s := range caso.sequencia {
				erro := 0
				if s == "failed" {
					erro = 131026
				}
				c.processarCorpo(t, notificacao(t, valorStatus(c.numero, st{wamid: "wamid.saida", status: s, ts: int64(2000 + i), erro: erro})))
			}
			if _, status := c.mensagem(t, "wamid.saida"); status != caso.final {
				t.Fatalf("esperava %s, veio %s", caso.final, status)
			}
		})
	}
}

func TestStatus_MensagemDesconhecidaNaoQuebra(t *testing.T) {
	c := novoCenario(t)
	c.processarCorpo(t, notificacao(t, valorStatus(c.numero, st{wamid: "wamid.que.nao.existe", status: "read", ts: 1000})))
}
