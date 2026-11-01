package bi

import "testing"

func TestTarja(t *testing.T) {
	casos := map[string]struct{ texto, nome, quero string }{
		"nome":             {"Oi, aqui é a José Silva", "José Silva", "Oi, aqui é a [NOME]"},
		"cpf":              {"meu CPF 123.456.789-09", "", "meu CPF [CPF]"},
		"cnpj":             {"empresa 12.345.678/0001-95 ok", "", "empresa [CNPJ] ok"},
		"cnpj sem pontos":  {"cnpj 12345678000195", "", "cnpj [CNPJ]"},
		"email":            {"mande para ana.p+x@mail.com.br", "", "mande para [EMAIL]"},
		"telefone com ddd": {"liga (11) 98765-4321", "", "liga [TELEFONE]"},
		"telefone +55":     {"+55 11 98765-4321", "", "[TELEFONE]"},
		"telefone sem ddd": {"liga 98765-4321 ou 3456-7890", "", "liga [TELEFONE] ou [TELEFONE]"},
		"valor fica":       {"paguei 1200,00 dia 28", "", "paguei 1200,00 dia 28"},
	}
	for nome, c := range casos {
		if got := tarjar(c.texto, c.nome); got != c.quero {
			t.Errorf("%s: tarjar(%q) = %q, quero %q", nome, c.texto, got, c.quero)
		}
	}
}
