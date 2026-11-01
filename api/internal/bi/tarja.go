package bi

import (
	"regexp"
	"strings"
)

// Dado pessoal que não vai ao provedor (spec 039, Riscos; rules/seguranca.md). A ordem importa: e-mail antes dos
// números, CNPJ antes do CPF, telefone por último (o mais frouxo).
var tarjas = []struct {
	marcador string
	re       *regexp.Regexp
}{
	{"[EMAIL]", regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)},
	{"[CNPJ]", regexp.MustCompile(`\d{2}\.?\d{3}\.?\d{3}/?\d{4}-?\d{2}`)},
	{"[CPF]", regexp.MustCompile(`\d{3}\.?\d{3}\.?\d{3}-?\d{2}`)},
	{"[TELEFONE]", regexp.MustCompile(`(?:\+?55[\s-]?)?(?:\(?\d{2}\)?[\s-]?)?9?\d{4}[\s-]?\d{4}`)},
}

// tarjar tira do texto o nome do contato (inteiro e cada parte com 3 letras ou mais), e-mail, CNPJ, CPF e telefone.
func tarjar(texto, nome string) string {
	for _, parte := range append([]string{nome}, strings.Fields(nome)...) {
		if len([]rune(parte)) < 3 {
			continue
		}
		// O \b do RE2 é só ASCII ("José" escaparia); a borda é qualquer coisa que não seja letra ou número.
		re := regexp.MustCompile(`(?i)(^|[^\p{L}\p{N}])` + regexp.QuoteMeta(parte) + `([^\p{L}\p{N}]|$)`)
		texto = re.ReplaceAllString(texto, "${1}[NOME]${2}")
	}
	for _, t := range tarjas {
		texto = t.re.ReplaceAllString(texto, t.marcador)
	}
	return texto
}
