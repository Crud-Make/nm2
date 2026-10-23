package instagram

import "testing"

// Cenários da spec 001 (Instagram): 3, 6, 8, 11, 17 a 22.

func msgIG(mid, texto string, extra map[string]any) map[string]any {
	m := map[string]any{"mid": mid}
	if texto != "" {
		m["text"] = texto
	}
	for k, v := range extra {
		m[k] = v
	}
	return map[string]any{"message": m}
}

func TestProcessar_MensagemNormalERepetida(t *testing.T) {
	c := novoCenario(t)
	corpo := corpoIG(t, c.conta, ev("igsid-1", c.conta, 1000, msgIG("mid.1", "Olá pelo Direct", nil)))
	c.processarCorpo(t, corpo)
	c.processarCorpo(t, corpo)
	if l := c.mensagem(t, "mid.1"); l.tipo != "text" || l.direcao != "entrada" {
		t.Fatalf("esperava texto de entrada, veio %+v", l)
	}
	if n := c.contar(t, "SELECT count(*) FROM mensagens WHERE canal = 'instagram' AND id_externo = 'mid.1' AND tenant_id = (SELECT tenant_id FROM canais_instagram WHERE ig_conta_id = $1)", c.conta); n != 1 {
		t.Fatalf("a reentrega duplicou: %d", n)
	}
}

func TestProcessar_UmCorpoComDoisEscritorios(t *testing.T) {
	a, b := novoCenario(t), novoCenario(t)
	corpo := corpoIG(t, a.conta, ev("igsid-1", a.conta, 1000, msgIG("mid.a", "para A", nil)))
	extra := corpoIG(t, b.conta, ev("igsid-1", b.conta, 1000, msgIG("mid.b", "para B", nil)))
	a.processarCorpo(t, juntarEntradas(t, corpo, extra))
	if a.mensagem(t, "mid.a").direcao != "entrada" || b.mensagem(t, "mid.b").direcao != "entrada" {
		t.Fatal("cada conta devia cair no próprio escritório")
	}
	if n := a.contar(t, "SELECT count(*) FROM mensagens m JOIN canais_instagram ca ON ca.tenant_id = m.tenant_id WHERE ca.ig_conta_id = $1 AND m.id_externo = 'mid.b'", a.conta); n != 0 {
		t.Fatal("a mensagem do escritório B apareceu no A")
	}
}

func TestProcessar_ContaSemCanalVaiParaQuarentenaEOLoteSegue(t *testing.T) {
	c := novoCenario(t)
	corpo := juntarEntradas(t,
		corpoIG(t, "conta-sem-canal", ev("igsid-x", "conta-sem-canal", 1000, msgIG("mid.x", "x", nil))),
		corpoIG(t, c.conta, ev("igsid-1", c.conta, 1000, msgIG("mid.1", "segue", nil))),
	)
	id := c.processarCorpo(t, corpo)
	if c.mensagem(t, "mid.1").tipo != "text" {
		t.Fatal("a conta conhecida do lote devia entrar")
	}
	if n := c.contar(t, "SELECT count(*) FROM webhooks_instagram WHERE id = $1 AND quarentena LIKE '%conta-sem-canal%'", id); n != 1 {
		t.Fatal("a conta sem canal devia ficar anotada na quarentena")
	}
}

func TestProcessar_EcoLidoApagadaReacaoETipos(t *testing.T) {
	c := novoCenario(t)
	c.processarCorpo(t, corpoIG(t, c.conta,
		ev("igsid-1", c.conta, 1000, msgIG("mid.cliente", "oi", nil)),
		ev(c.conta, "igsid-1", 2000, msgIG("mid.eco", "respondi pelo app", map[string]any{"is_echo": true})),
		ev("igsid-1", c.conta, 3000, map[string]any{"read": map[string]any{"mid": "mid.eco"}}),
		ev("igsid-1", c.conta, 4000, map[string]any{"reaction": map[string]any{"mid": "mid.eco", "action": "react", "emoji": "❤️"}}),
		ev("igsid-1", c.conta, 5000, msgIG("mid.temp", "", map[string]any{"attachments": []map[string]any{{"type": "ephemeral"}}})),
		ev("igsid-1", c.conta, 6000, msgIG("mid.nao", "", map[string]any{"is_unsupported": true})),
		ev("igsid-1", c.conta, 7000, msgIG("mid.cliente", "", map[string]any{"is_deleted": true})),
	))
	eco := c.mensagem(t, "mid.eco")
	if eco.direcao != "saida" || eco.status != "lida" || eco.reacao == nil || *eco.reacao != "❤️" {
		t.Fatalf("eco devia ser saída, lida e com reação; veio %+v", eco)
	}
	for mid, tipo := range map[string]string{"mid.temp": "midia_temporaria", "mid.nao": "nao_suportada", "mid.cliente": "apagada"} {
		if l := c.mensagem(t, mid); l.tipo != tipo {
			t.Fatalf("%s: esperava %s, veio %s", mid, tipo, l.tipo)
		}
	}
}

func TestProcessar_RemoverReacao(t *testing.T) {
	c := novoCenario(t)
	c.processarCorpo(t, corpoIG(t, c.conta,
		ev("igsid-1", c.conta, 1000, msgIG("mid.1", "oi", nil)),
		ev("igsid-1", c.conta, 2000, map[string]any{"reaction": map[string]any{"mid": "mid.1", "action": "react", "emoji": "👍"}}),
		ev("igsid-1", c.conta, 3000, map[string]any{"reaction": map[string]any{"mid": "mid.1", "action": "unreact"}}),
	))
	if l := c.mensagem(t, "mid.1"); l.reacao != nil {
		t.Fatalf("a reação devia ter sido removida, veio %q", *l.reacao)
	}
}
