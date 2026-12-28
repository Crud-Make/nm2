package historico

import (
	"encoding/json"
	"strings"
	"testing"
)

// Valores falsos montados por concatenação: o gitleaks do CI reprova credencial literal.
var (
	senhaA = "Abc" + "@12345"
	senhaX = "Xyz" + "789!"
	chaveL = "abcdefgh" + "12345678"
)

type casoCredencial struct {
	nome  string
	linha map[string]any
	vaza  []string // nenhum destes trechos pode sobrar na cópia sanitizada
}

func titulo(s string) map[string]any       { return map[string]any{"titulo": s} }
func meta(m map[string]any) map[string]any { return map[string]any{"metadados_parciais": m} }

// casosCredencial são os exemplos da revisão de segurança da spec 094, Fase 2.
func casosCredencial() []casoCredencial {
	return []casoCredencial{
		{"senha é", titulo("a senha é " + senhaA), []string{senhaA}},
		{"senha espaço", titulo("senha " + senhaA), []string{senhaA}},
		{"login barra", titulo("login: joao / " + senhaX), []string{senhaX}},
		{"usuario senha", titulo("usuário: joao senha " + senhaX), []string{senhaX}},
		{"credenciais pipe", titulo("credenciais do INSS: joao | " + senhaX), []string{senhaX}},
		{"dois-pontos largo", titulo("senha：" + senhaX), []string{senhaX}},
		{"pw", titulo("pw: hunter" + "2"), []string{"hunter2"}},
		{"api-key", titulo("api-key: " + chaveL), []string{chaveL}},
		{"secret", titulo("secret: " + chaveL), []string{chaveL}},
		{"token espaço", titulo("token abcdef" + "123456"), []string{"abcdef123456"}},
		{"PIN", titulo("PIN " + "1234"), []string{"1234"}},
		{"2FA", titulo("código 2FA: " + "123456"), []string{"123456"}},
		{"basic", titulo("Authorization: Basic " + "dXNlcjpw" + "YXNzd29yZA=="), []string{"dXNlcjpw"}},
		{"bearer curto", titulo("Bearer " + "abc"), []string{"abc"}},
		{"client_secret", titulo("https://x.com/cb?client_secret=" + chaveL + "&a=1"), []string{chaveL}},
		{"sig", titulo("https://x.com/f.pdf?sig=" + chaveL), []string{chaveL}},
		{"stripe", titulo("chave sk" + "_live_" + "51HfakeFAKE0000"), []string{"51HfakeFAKE0000"}},
		{"gitlab", titulo("glp" + "at-" + "FAKEfake000000000000"), []string{"FAKEfake000000000000"}},
		{"pem", titulo("-----BEGIN " + "RSA PRIVATE KEY-----\nMIIBfake\n-----END RSA PRIVATE KEY-----"), []string{"MIIBfake"}},
		{"akia colada", titulo("xAK" + "IAABCDEFGHIJKLMNOP"), []string{"ABCDEFGHIJKLMNOP"}},
		{"jwt curto", titulo("eyJ" + "hbGc.eyJ" + "zdWI.c2ln"), []string{"zdWI"}},
		{"metadados", meta(map[string]any{"senha": senhaX, "pin": "4321", "token_api": "abcdEFGH" + "1234"}),
			[]string{senhaX, "4321", "abcdEFGH1234"}},
		{"numero", meta(map[string]any{"senha": json.Number("123456")}), []string{"123456"}},
		{"objeto", meta(map[string]any{"auth": map[string]any{"u": "joao", "p": senhaX}}), []string{senhaX, "joao"}},
		{"booleano", meta(map[string]any{"2fa": true}), []string{"true"}},
		{"chave segredo", meta(map[string]any{"senha=" + "Xyz789": "ok"}), []string{"Xyz789"}},
	}
}

// Spec 094, Fase 2: todo exemplo da revisão some da cópia e o registro nasce "a revisar".
func TestSanitizarCredenciais(t *testing.T) {
	for _, c := range casosCredencial() {
		t.Run(c.nome, func(t *testing.T) {
			s := sanitizarLinha(c.linha)
			saida := string(canonico(c.linha))
			for _, v := range c.vaza {
				if strings.Contains(saida, v) || strings.Contains(strings.Join(s.campos, " "), v) {
					t.Errorf("vazou %q: %s campos=%v", v, saida, s.campos)
				}
			}
			if !s.aRevisar || len(s.campos) == 0 {
				t.Errorf("aRevisar=%v campos=%v, quero true e ao menos um campo", s.aRevisar, s.campos)
			}
		})
	}
}

// Falso positivo aceitável vai para a revisão do admin; texto comum não é tocado nem vai para a revisão.
func TestSanitizarFalsoPositivoETextoComum(t *testing.T) {
	for _, txt := range []string{"Reunião sobre senha do portal com cliente", "Token de acesso expira em 12/03",
		"login 2024 do sistema novo", "Palavra-chave: contrato", "senha incorreta no PJe"} {
		if s := sanitizarLinha(titulo(txt)); !s.aRevisar {
			t.Errorf("falso positivo aceitável tem de ir para a revisão: %q", txt)
		}
	}
	if s := sanitizarLinha(meta(map[string]any{"author": "Maria"})); !s.aRevisar {
		t.Error("chave com auth vai para a revisão")
	}
	for _, txt := range []string{"Audiência de instrução 12/03", "Processo 0001234-56.2026.8.26.0100",
		"Prazo passa para 15/03, cliente pediu cópia da petição", "https://app.clickup.com/t/86a1b2c3d"} {
		v := titulo(txt)
		if s := sanitizarLinha(v); s.aRevisar || v["titulo"] != txt {
			t.Errorf("texto comum mexido: %q -> %v (aRevisar=%v)", txt, v["titulo"], s.aRevisar)
		}
	}
}

// clickup_id com cara de segredo é recusado; chave desconhecida com cara de segredo não sai crua no relatório.
func TestLerLinhaIDEChaveSensivel(t *testing.T) {
	for _, id := range []string{"senha=" + senhaX, "sk" + "_live_" + "51HfakeFAKE0000", "token " + chaveL} {
		_, probs := lerLinha(1, []byte(`{"clickup_id":"`+id+`"}`))
		if len(probs) != 1 || probs[0].Campo != "clickup_id" {
			t.Errorf("id %q: %+v, quero recusado", id, probs)
		}
	}
	if _, probs := lerLinha(1, []byte(`{"clickup_id":"86a1b2c3d"}`)); len(probs) != 0 {
		t.Errorf("id comum recusado: %+v", probs)
	}
	_, probs := lerLinha(1, []byte(`{"clickup_id":"t1","senha=Xyz`+`789":"ok"}`))
	if len(probs) != 1 || strings.Contains(probs[0].Campo, "Xyz789") {
		t.Errorf("nome de chave cru no relatório: %+v", probs)
	}
}
