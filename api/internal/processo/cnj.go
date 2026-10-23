package processo

import (
	"regexp"
	"strings"
)

// Com máscara (NNNNNNN-DD.AAAA.J.TR.OOOO) ou os 20 dígitos colados; \b evita pegar pedaço de número maior.
var padraoCNJ = regexp.MustCompile(`\b(\d{7}-\d{2}\.\d{4}\.\d\.\d{2}\.\d{4}|\d{20})\b`)

// ExtrairCNJ devolve o primeiro número CNJ válido do texto, normalizado em 20 dígitos.
func ExtrairCNJ(texto string) (string, bool) {
	for _, achado := range padraoCNJ.FindAllString(texto, -1) {
		numero := strings.NewReplacer("-", "", ".", "").Replace(achado)
		if digitoValido(numero) {
			return numero, true
		}
	}
	return "", false
}

// digitoValido confere o DD pelo módulo 97 da Resolução CNJ 65/2008: N AAAA J TR OOOO DD mod 97 = 1.
func digitoValido(numero string) bool {
	reordenado := numero[:7] + numero[9:] + numero[7:9]
	resto := 0
	for _, d := range reordenado {
		resto = (resto*10 + int(d-'0')) % 97
	}
	return resto == 1
}
