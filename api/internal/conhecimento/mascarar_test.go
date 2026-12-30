package conhecimento

import "testing"

func TestMascararSenhas(t *testing.T) {
	casos := map[string]string{
		"PJe login: 123 senha: Abc#1 ok":        "PJe login: 123 senha: [protegida] ok",
		"Senha do INSS = xyz\nprox":             "Senha do INSS = [protegida]\nprox",
		"login/senha: fulano/segredo":           "login/senha: [protegida]",
		"PASSWORD:qwe":                          "PASSWORD:[protegida]",
		"pwd = 9":                               "pwd = [protegida]",
		"a senha incorreta trava o portal":      "a senha incorreta trava o portal",
		"senha: [protegida]":                    "senha: [protegida]",
		"Senhas e passwords não aparecem aqui.": "Senhas e passwords não aparecem aqui.",
	}
	for entrada, quer := range casos {
		if got := mascararSenhas(entrada); got != quer {
			t.Errorf("mascararSenhas(%q) = %q, quer %q", entrada, got, quer)
		}
	}
}

func TestMascararCredenciaisDoEscritorio(t *testing.T) {
	r := CredencialRemovida
	casos := map[string]string{
		"gov.br: 123.456.789-00 / Abc@123":      "gov.br: 123.456.789-00 / " + r,
		"GOV.BR - 12345678900/segredo1":         "GOV.BR - 12345678900/" + r,
		"senha gov Abc123 ok":                   "senha gov " + r + " ok",
		"senha do gov.br - X9y":                 "senha do gov.br: " + r,
		"login: fulano senha: s3nh4":            "login: fulano senha: " + r,
		"Senha:X1":                              "Senha: " + r,
		"token=ghp_aaa":                         "token: " + r,
		"a senha foi enviada ao cliente":        "a senha foi enviada ao cliente",
		"CPF 123.456.789-00 de Maria da Silva":  "CPF 123.456.789-00 de Maria da Silva",
		"acesse o gov.br com o cliente":         "acesse o gov.br com o cliente",
		"PIN: 0000":                             "PIN: " + r,
		"chave_api: Ficticia-1":                 "chave_api: " + r,
		"Chaves: Ficticia-1":                    "Chaves: " + r,
		"passcode: Ficticia-1":                  "passcode: " + r,
		"Login / Senha: joao / Ficticia-1 ok":   "Login / Senha: " + r + " ok",
		"login e senha do PJe: joao/Ficticia-1": "login e senha do PJe: " + r,
	}
	for entrada, quer := range casos {
		got := MascararCredenciais(entrada)
		if got != quer {
			t.Errorf("MascararCredenciais(%q) = %q, quer %q", entrada, got, quer)
		}
		if MascararCredenciais(got) != got {
			t.Errorf("máscara não idempotente em %q", got)
		}
	}
}

// A palavra que só começa com pass, pin ou chave não é rótulo: o nome da parte e o título da tarefa ficam inteiros.
func TestMascararCredenciaisPoupaOutrasPalavras(t *testing.T) {
	for _, texto := range []string{
		"Polo passivo: Banco Teste S.A.", "Legitimidade passiva - Réu Teste", "João Pinheiro - Contestação", "Maria Pinto: Inicial",
		"Ana Passos - Recurso", "Caio Chaves - Recurso", "Passaporte: FX000000", "Passagem: R$ 300", "Pindamonhangaba - SP",
	} {
		if got := MascararCredenciais(texto); got != texto {
			t.Errorf("MascararCredenciais(%q) = %q, quer sem mudança", texto, got)
		}
	}
}

// No markdown o rótulo vem em negrito e o valor pode vir depois de uma marca ou na linha de baixo.
func TestMascararCredenciaisNoMarkdown(t *testing.T) {
	r := CredencialRemovida
	casos := map[string]string{
		"**Senha:** Ficticia-1 fim":              "Senha: " + r + " fim",
		"**Senha**: Ficticia-1":                  "Senha: " + r,
		"__Senha:__ Ficticia-1":                  "Senha: " + r,
		"_Token_: Ficticia-1":                    "Token: " + r,
		"`Chave:` Ficticia-1":                    "Chave: " + r,
		"* **PIN:** 0000":                        "* PIN: " + r,
		"- **Login / Senha:** joao / Fict-1 ok":  "- Login / Senha: " + r + " ok",
		"**Senha:**\nFicticia-1\nfim":            "Senha: " + r + "\nfim",
		"Senha:\n- Ficticia-1\nfim":              "Senha: " + r + "\nfim",
		"Senha:\n```\nFicticia-1\n```":           "Senha: " + r + "\n```",
		"| Senha: | Ficticia-1 |":                "| Senha: " + r + " |",
		"**Prazo:** hoje\n**Senha:** Ficticia-1": "**Prazo:** hoje\nSenha: " + r,
		"**Senha:**":                             "**Senha:**",
		"**Prazo:** _amanhã_ `art. 319`":         "**Prazo:** _amanhã_ `art. 319`",
	}
	for entrada, quer := range casos {
		got := MascararCredenciais(entrada)
		if got != quer {
			t.Errorf("MascararCredenciais(%q) = %q, quer %q", entrada, got, quer)
		}
		if MascararCredenciais(got) != got {
			t.Errorf("máscara não idempotente em %q", got)
		}
	}
}
