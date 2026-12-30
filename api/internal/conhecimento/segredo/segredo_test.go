package segredo

import (
	"strings"
	"testing"
)

// Chaves falsas montadas por concatenação: o gitleaks e o GitHub recusam o formato escrito inteiro.
func chavesFalsas() map[string]string {
	return map[string]string{
		"openai":     "sk" + "-proj-" + strings.Repeat("A", 40),
		"anthropic":  "sk" + "-ant-api03-" + strings.Repeat("N", 40),
		"google":     "AI" + "za" + strings.Repeat("C", 35),
		"meta":       "EA" + "A" + strings.Repeat("D", 100),
		"github":     "gh" + "p_" + strings.Repeat("e", 36),
		"github pat": "github" + "_pat_" + strings.Repeat("L", 22) + "_" + strings.Repeat("m", 59),
		"aws":        "AK" + "IA" + strings.Repeat("F", 16),
		"clickup":    "pk" + "_00000000_" + strings.Repeat("G", 32),
		"jwt":        "ey" + "J" + strings.Repeat("i", 20) + ".ey" + "J" + strings.Repeat("j", 30) + "." + strings.Repeat("k", 43),
		"stripe":     "sk" + "_live_" + strings.Repeat("h", 24),
		"gitlab":     "glp" + "at-" + strings.Repeat("o", 20),
		"slack":      "xox" + "b-" + "0000000000-" + strings.Repeat("p", 12),
	}
}

// Spec 115, item 18: a chave de serviço sai sem rótulo nenhum, no meio da frase e dentro do JSON; o resto fica.
func TestTrocarChaves(t *testing.T) {
	for nome, chave := range chavesFalsas() {
		for _, molde := range []string{"Testei com X e voltou", `{"texto":"usa X no rodapé"}`, "chave: X", "**X**"} {
			got := Trocar(strings.Replace(molde, "X", chave, 1))
			if strings.Contains(got, chave[len(chave)-12:]) || !strings.Contains(got, Marca) {
				t.Errorf("%s em %q: %q", nome, molde, got)
			}
			if Trocar(got) != got {
				t.Errorf("%s: não idempotente em %q", nome, got)
			}
		}
	}
	if got := TrocarChaves("https://joao:" + "Ficticia1" + "@portal.exemplo.com/x"); got != "https://"+Marca+"@portal.exemplo.com/x" {
		t.Errorf("senha no link: %q", got)
	}
}

// Sem ":" só sai o que tem cara de senha, e só perto do rótulo; sozinha, só a senha forte.
func TestTrocarSoltos(t *testing.T) {
	casos := map[string]string{
		"a senha é Teste2030 ou Teste2031": "a senha é " + Marca + " ou " + Marca,
		"Senha\nteste2030\nfim":            "Senha\n" + Marca + "\nfim",
		"```text\nFicticia@12\n```":        "```text\n" + Marca + "\n```",
		"senha antiga ana@123":             "senha antiga " + Marca,
		"ana@123":                          Marca,
		"| Cliente | Senha GOV |\n|---|---|\n| Ana | 123456 |\n| Bia | ok |\n| Lia | fulana12 (nova) |": "| Cliente | Senha GOV |\n|---|---|\n| Ana | " +
			Marca + " |\n| Bia | ok |\n| Lia | " + Marca + " (nova) |",
		"Cliente | Senha | Prazo 2030\nAna | 987654 | 12345678":            "Cliente | Senha | Prazo 2030\nAna | " + Marca + " | 12345678",
		`{"id":12,"texto":"| Ana | Senha |\n|---|---|\n| Bia | 123456 |"}`: `{"id":12,"texto":"| Ana | Senha |\n|---|---|\n| Bia | ` + Marca + ` |"}`,
		"Tarefa,Senha GOV (short text),Prazo\n\"Ana, BPC\",FULANO12,12345678\nBia,,12/03\n": "Tarefa,Senha GOV (short text),Prazo\n\"Ana, BPC\"," +
			Marca + ",12345678\nBia,,12/03\n",
		"Senha GOV | girassol\nCidade | Salvador1":                    "Senha GOV | girassol\nCidade | Salvador1",
		`{"campo":"Senha GOV","valor":""}` + "\nsenha do INSS X1y2z3": `{"campo":"Senha GOV","valor":""}` + "\nsenha do INSS " + Marca,
		`{"texto":"gov.br: 000.000.000-00 / X1y2","autor":"Ana"}`:     `{"texto":"gov.br: 000.000.000-00 / ` + Marca + `","autor":"Ana"}`,
		"gov.br: https://www.gov.br/pt-br/servicos":                   "gov.br: https://www.gov.br/pt-br/servicos",
		"gov.br - https://sso.acesso.gov.br/login?x=1":                "gov.br - https://sso.acesso.gov.br/login?x=1",
		"Acesso gov.br: www.gov.br/meuinss":                           "Acesso gov.br: www.gov.br/meuinss",
		"gov.br: sso.acesso.gov.br/login":                             "gov.br: sso.acesso.gov.br/login",
		"gov.br: ligar / confirmar":                                   "gov.br: ligar / confirmar",
		"gov.br: ana@exemplo.com / girassol":                          "gov.br: ana@exemplo.com / " + Marca,
		"gov.br: 000.000.000-00/girassol":                             "gov.br: 000.000.000-00/" + Marca,
		"Senha:\n```":                                                 "Senha:\n```",
		"senha\u00a0do\u00a0INSS\u00a0fulano12":                       "senha do INSS " + Marca,
		"prazo\u00a0da senha\u00a0hoje":                               "prazo\u00a0da senha\u00a0hoje",
		"wifi: senha cafezinho2030":                                   "wifi: senha " + Marca,
		"| Senha GOV | teste2030 | ok |":                              "| Senha GOV | " + Marca + " | ok |",
		"MEU INSS: Fulano2030@":                                       "MEU INSS: " + Marca,
		"Meu INSS: fulano2030":                                        "Meu INSS: " + Marca,
		"Senhas: Meu INSS fulano-123, PJe Teste2030":                  "Senhas: Meu INSS " + Marca + ", PJe " + Marca,
		"000.000.000-00 / fulano2030 ok":                              "000.000.000-00 / " + Marca + " ok",
		"000.000.000-00  \nFu12345678.":                               "000.000.000-00  \n" + Marca + ".",
		"```text\nfulano123  \n+55 71 90000-0000\n```":                "```text\n" + Marca + "  \n+55 71 90000-0000\n```",
		"Meu INSS: B31/123.456.789-0":                                 "Meu INSS: B31/123.456.789-0",
		"gov.br: pendente desde 2024":                                 "gov.br: pendente desde 2024",
		"000.000.000-00, nb1234567890":                                "000.000.000-00, nb1234567890",
		"000.000.000-00\nRg:00.000.000-0":                             "000.000.000-00\nRg:00.000.000-0",
		"000.000.000-00 fulano2030@exemplo.com":                       "000.000.000-00 fulano2030@exemplo.com",
		"```\nContrato2024\nlista: `fulano123`":                       "```\nContrato2024\nlista: `fulano123`",
		"PIN: INSS 4321":                                              "PIN: INSS " + Marca,
		"PIN - 4321":                                                  "PIN: " + Marca,
		"senha - 1234":                                                "senha: " + Marca,
		"| Recuperar senha | Ana | 12345678 |":                        "| Recuperar senha | Ana | 12345678 |",
		"Recuperar senha INSS - 2024":                                 "Recuperar senha INSS - 2024",
		"Recuperar senha gov - B31":                                   "Recuperar senha gov - B31",
		"Pedir senha do INSS, CNIS e CTPS 1234567":                    "Pedir senha do INSS, CNIS e CTPS 1234567",
		"senha entregue. Protocolo 12345678":                          "senha entregue. Protocolo 12345678",
		"senha do processo 1234567 no fórum":                          "senha do processo 1234567 no fórum",
		"## Recuperar senha (86adx58y4)":                              "## Recuperar senha (86adx58y4)",
		"## Recuperar senha (17abcd12abc)":                            "## Recuperar senha (17abcd12abc)",
		"Senha com a Ana, e-mail Ana1@exemplo.com":                    "Senha com a Ana, e-mail Ana1@exemplo.com",
		"a senha chega às 15h30 no +5571900000000":                    "a senha chega às 15h30 no +5571900000000",
		"Audiência com @Ana1 e custo de R$1.500,00":                   "Audiência com @Ana1 e custo de R$1.500,00",
		"Senha do INSS ok. Audiência: 12/03/2025 às 14h":              "Senha do INSS ok. Audiência: 12/03/2025 às 14h",
		"Senha:\nTelefone: 7190000000":                                "Senha:\nTelefone: 7190000000",
		"Senha:\nSenha do INSS: abc123":                               "Senha:\nSenha do INSS: " + Marca,
		"falta a senha e a senha do INSS: segredo":                    "falta a senha e a senha do INSS: " + Marca,
		"Senha do gov e do INSS: segredo":                             "Senha do gov e do INSS: " + Marca,
		"Pedir senha e prazo: hoje":                                   "Pedir senha e prazo: hoje",
		"Senha com o cliente: Maria vai enviar":                       "Senha com o cliente: Maria vai enviar",
		"chave Pix do escritório: 00.000.000/0001-00 (Banco)":         "chave Pix do escritório: 00.000.000/0001-00 (Banco)",
		"Chave PIX: 71900000000":                                      "Chave PIX: 71900000000",
		"Acessos: Portal do banco ficticia2030, teste2031":            "Acessos: Portal do banco " + Marca + ", " + Marca,
		"Acesso: https://exemplo.com/abc2030 sala1234 anexo1":         "Acesso: https://exemplo.com/abc2030 sala1234 anexo1",
		"Acessos: 1500 em 12/2030, art. 5 da Lei 8213/91":             "Acessos: 1500 em 12/2030, art. 5 da Lei 8213/91",
	}
	for entrada, quer := range casos {
		got := Trocar(entrada)
		if got != quer {
			t.Errorf("Trocar(%q) = %q, quer %q", entrada, got, quer)
		}
		if Trocar(got) != got {
			t.Errorf("não idempotente em %q: %q", got, Trocar(got))
		}
	}
}

// Quem responde "qual a senha?" escreve só ela, ou "é X"; a mesma palavra respondendo a outra pergunta fica.
func TestTrocarResposta(t *testing.T) {
	const senha = "abacate-123"
	for _, resposta := range []string{"X", "É X", "agora é X", "É X, tudo minúsculo", "Resposta: É X"} {
		dita := strings.Replace(resposta, "X", senha, 1)
		for _, pergunta := range []string{"Qual a senha do portal?", "qual a senha\ndo portal:", "Senha do INSS da Maria"} {
			if got := TrocarResposta(pergunta, dita); got != strings.Replace(resposta, "X", Marca, 1) {
				t.Errorf("%q / %q = %q", pergunta, dita, got)
			}
		}
		if got := TrocarResposta("Qual o apelido da pasta?", dita); got != dita {
			t.Errorf("sem falar de senha: %q = %q", dita, got)
		}
	}
	for _, resposta := range []string{"É segunda-feira, às 14h", "É com o Pedro, ramal 2030", "Foi 15/12, sem resposta", "É nível-prata", ""} {
		if got := TrocarResposta("Quem tem a senha do portal?", resposta); got != resposta {
			t.Errorf("não é senha: %q = %q", resposta, got)
		}
	}
}

func TestDizQueFalta(t *testing.T) {
	for valor, quer := range map[string]bool{"Sim": true, "não": true, "Pendente desde maio": true, "ok.": true, " ": true,
		"ficticia2030": false, "Girassol": false, "1234": false} {
		if got := DizQueFalta(valor); got != quer {
			t.Errorf("DizQueFalta(%q) = %v, quer %v", valor, got, quer)
		}
	}
}

// O campo "Acesso gov.br" guarda login e senha: só a senha sai, então o nome dele não esconde o valor inteiro.
func TestNomeDeCredencial(t *testing.T) {
	casos := map[string]bool{"Senha do INSS": true, "SENHA GOV": true, "Token": true, "PIN": true, "Código de acesso": true,
		"Acesso gov.br": false, "Chave Pix": false, "Prazo": false, "Polo passivo": false}
	for nome, quer := range casos {
		if got := NomeDeCredencial(nome); got != quer {
			t.Errorf("NomeDeCredencial(%q) = %v, quer %v", nome, got, quer)
		}
	}
}
