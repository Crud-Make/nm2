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
		"gov.br: 123.456.789-00 / Abc@123":     "gov.br: 123.456.789-00 / " + r,
		"GOV.BR - 12345678900/segredo1":        "GOV.BR - 12345678900/" + r,
		"senha gov Abc123 ok":                  "senha gov " + r + " ok",
		"senha do gov.br - X9y":                "senha do gov.br: " + r,
		"login: fulano senha: s3nh4":           "login: fulano senha: " + r,
		"Senha:X1":                             "Senha: " + r,
		"token=ghp_aaa":                        "token: " + r,
		"a senha foi enviada ao cliente":       "a senha foi enviada ao cliente",
		"CPF 123.456.789-00 de Maria da Silva": "CPF 123.456.789-00 de Maria da Silva",
		"acesse o gov.br com o cliente":        "acesse o gov.br com o cliente",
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
