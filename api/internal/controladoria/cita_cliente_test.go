package controladoria

import "testing"

func TestCitaNome(t *testing.T) {
	for _, c := range []struct {
		texto, nome string
		quer        bool
	}{
		{"a maria souza paga dia 5", "maria aparecida de souza", true},
		{"a maria aparecida paga", "maria aparecida de souza", true},
		{"a maria da souza paga", "maria aparecida de souza", true},
		{"a maria do financeiro paga", "maria aparecida de souza", false},
		{"fale com souza", "maria aparecida de souza", false},
		{"veja a padaria ficticia ltda", "padaria ficticia", true},
		{"a acme pagou", "acme", true},
		{"o rh paga", "rh", false},
		{"qualquer texto", "", false},
	} {
		if got := citaNome(palavrasDoNome(c.texto), palavrasDoNome(c.nome)); got != c.quer {
			t.Errorf("%q cita %q = %v, quero %v", c.texto, c.nome, got, c.quer)
		}
	}
}
