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
