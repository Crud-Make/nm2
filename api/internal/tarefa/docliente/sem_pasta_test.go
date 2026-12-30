package docliente

import (
	"regexp"
	"testing"
)

func TestPadraoDoNome(t *testing.T) {
	for _, nome := range []string{"", "Jandira", "  Jandira. ", "%", "_ %"} {
		if p := padraoDoNome(nome); p != "" {
			t.Errorf("%q virou %q; nome de menos de duas palavras não se procura", nome, p)
		}
	}
	re := regexp.MustCompile("(?i)" + padraoDoNome("João  d'Ávila % (Conceição).*"))
	for texto, quer := range map[string]bool{
		"joao d'avila conceicao":              true,
		"Recurso_JOÃO D’ÁVILA, conceição: x":  true,
		"João\nd Avila\nConceiçao":            true,
		"João d'Ávila e Conceição":            false,
		"João d'Ávila da Silva Conceição":     false,
		"Joãozinho d'Ávila Conceição":         false,
		"São João d'Ávila Conceiçãozinha":     false,
		"João d'Ávila Conceição, sem ligação": true,
	} {
		if re.MatchString(texto) != quer {
			t.Errorf("%q: casou = %t", texto, !quer)
		}
	}
}
