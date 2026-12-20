package historico

import (
	"strings"
	"testing"
)

// Valores falsos montados por concatenação: o gitleaks do CI reprova credencial literal.
var (
	hexFalso    = "9f8e7d6c" + "5b4a3928" + "1706f5e4" + "d3c2b1a0"
	googleFalsa = "AIza" + "SyD" + "-FAKEfake0000000000" + "_abcdefghijkl"
	eaaFalso    = "EAAB" + "wzLixnjYBAO1ZBkZCZBx3mDqZCw8ZAZCo1rVZBn"
	jwtFalso    = "eyJ" + "hbGciOiJIUzI1NiJ9.eyJ" + "zdWIiOiIxIn0.c2lnbmF0dXJh"
)

type casoOfuscado struct {
	nome  string
	texto string
	vaza  []string // nenhum destes trechos pode sobrar na cópia sanitizada
}

// casosOfuscados são os achados da auditoria da sanitização (spec 094, Fase 2) e os que já passavam e não podem regredir.
func casosOfuscados() []casoOfuscado {
	return []casoOfuscado{
		{"senha fica", "a senha do certificado digital fica " + "qwerty" + "99", []string{"qwerty99"}},
		{"senha dois-pontos janela", "senha do certificado digital: " + "qwerty", []string{"qwerty"}},
		{"token hex", "token gerado " + hexFalso, []string{hexFalso, "9f8e7d6c"}},
		{"hex isolado", "anotado " + hexFalso + " no card", []string{hexFalso}},
		{"leet s3nha", "s3nha: " + "abc" + "123", []string{"abc123"}},
		{"leet senh@", "senh@: " + "abc" + "123", []string{"abc123"}},
		{"espaçada", "S E N H A: " + "abc" + "123", []string{"abc123"}},
		{"fullwidth", "ＳＥＮＨＡ: " + "abc" + "123", []string{"abc123"}},
		{"fullwidth valor", "ＳＥＮＨＡ：ａｂｃ" + "１２３", []string{"abc123", "ａｂｃ１２３"}},
		{"pass phrase", "pass phrase: correct horse " + "battery staple", []string{"correct", "horse", "battery", "staple"}},
		{"2fa espaçado", "código 2FA: 123 " + "456", []string{"123", "456"}},
		{"otp espaçado", "OTP 12 34 " + "56", []string{"12 34", "56"}},
		{"google", "chave " + googleFalsa, []string{"SyD", "FAKEfake"}},
		{"google colada", "key=" + googleFalsa, []string{"SyD"}},
		{"ghp", "ghp" + "_" + "FAKEfake0000000000000000000000000000", []string{"FAKEfake0000"}},
		{"github_pat", "github" + "_pat_" + "11FAKE0000_fakeFAKE0000", []string{"11FAKE0000"}},
		{"xoxb", "xox" + "b-" + "1234567890-FAKEfake", []string{"1234567890-FAKEfake"}},
		{"akia", "AK" + "IAABCDEFGHIJKLMNOP", []string{"ABCDEFGHIJKLMNOP"}},
		{"sk-ant", "sk" + "-ant-api03-" + "FAKEfake0000000000", []string{"FAKEfake0000000000"}},
		{"url", "https://joao:" + "Xyz" + "789@portal.x.com", []string{"Xyz789"}},
		{"access_token", "https://x.com/?access_token=" + "abc" + "123def", []string{"abc123def"}},
		{"bearer jwt", "Authorization: Bearer " + jwtFalso, []string{"zdWIiOiIxIn0"}},
		{"openssh", "-----BEGIN " + "OPENSSH PRIVATE KEY-----\nb3BlbnNzaF9ma2Vr\n-----END OPENSSH PRIVATE KEY-----", []string{"b3BlbnNzaF9ma2Vr"}},
		{"eaa", "token da Meta " + eaaFalso, []string{eaaFalso}},
		{"pwd=", "pwd=" + "hunter" + "22", []string{"hunter22"}},
		{"senha é", "a senha é " + "12" + "34", []string{"1234"}},
		{"pin", "PIN " + "48" + "21", []string{"4821"}},
		{"senha quebra", "Senha\n" + "abc" + "123!", []string{"abc123!"}},
		{"nbsp", "senha:\u00a0" + "abc" + "123", []string{"abc123"}},
		{"login barra", "login: joao / " + "Xyz" + "789!", []string{"Xyz789!"}},
	}
}

// Spec 094, Fase 2: credencial ofuscada ou partida some inteira e o registro nasce "a revisar".
func TestSanitizarOfuscado(t *testing.T) {
	for _, c := range casosOfuscados() {
		t.Run(c.nome, func(t *testing.T) {
			v := titulo(c.texto)
			s := sanitizarLinha(v)
			saida := v["titulo"].(string)
			for _, x := range c.vaza {
				if strings.Contains(saida, x) {
					t.Errorf("vazou %q: %q", x, saida)
				}
			}
			if !s.aRevisar || len(s.campos) == 0 {
				t.Errorf("aRevisar=%v campos=%v, quero true e ao menos um campo", s.aRevisar, s.campos)
			}
		})
	}
}

// Texto jurídico comum não perde conteúdo: número CNJ, CPF e frase sem valor de credencial ficam como vieram.
func TestSanitizarOfuscadoTextoJuridico(t *testing.T) {
	for _, txt := range []string{"a senha do processo foi entregue ao cliente", "Processo 0000000-00.0000.0.00.0000",
		"CPF 123.456.789-09 do autor", "Processo 0001234-56.2026.8.26.0100 distribuído", "o token do processo foi enviado",
		"Senha incorreta no portal", "Prazo passa para 15/03"} {
		v := titulo(txt)
		sanitizarLinha(v)
		if v["titulo"] != txt {
			t.Errorf("texto comum mexido: %q -> %q", txt, v["titulo"])
		}
	}
}
