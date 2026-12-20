package historico

import (
	"regexp"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// leet são as trocas de letra por número ou símbolo vistas em anotação de senha ("s3nha", "senh@", "pa$$").
var leet = map[rune]string{'a': "a@4", 'e': "e3", 'i': "i1!", 'o': "o0", 's': "s5$"}

// ofuscado acha o nome de credencial escrito com leet ou com as letras separadas ("S E N H A").
type ofuscado struct {
	re      *regexp.Regexp
	palavra string
}

var ofuscados = func() []ofuscado {
	var out []ofuscado
	for _, p := range []string{"senha", "password", "token", "chave", "secret", "segredo", "pass"} {
		partes := make([]string, 0, len(p))
		for _, r := range p {
			partes = append(partes, "["+regexp.QuoteMeta(string(r)+leet[r])+"]")
		}
		re := regexp.MustCompile(`(?i)(^|[^\p{L}\p{N}])` + strings.Join(partes, `[ ._-]?`) + `($|[^\p{L}\p{N}])`)
		out = append(out, ofuscado{re, p})
	}
	return out
}()

// normalizar devolve o texto em NFKC (largura total vira ASCII) e com o nome de credencial ofuscado escrito por extenso;
// serve só para achar a credencial, o texto comum segue como veio.
func normalizar(t string) string {
	t = norm.NFKC.String(t)
	for _, o := range ofuscados {
		// o separador de fora é consumido: "senh@ senh@" pede outra passada
		for n := o.re.ReplaceAllString(t, "${1}"+o.palavra+"${2}"); n != t; n = o.re.ReplaceAllString(t, "${1}"+o.palavra+"${2}") {
			t = n
		}
	}
	return t
}

// marcas conta os valores já trocados (o marcador do histórico e o da máscara de senha do acervo).
func marcas(t string) int {
	return strings.Count(t, removida) + strings.Count(t, "[protegida]")
}
