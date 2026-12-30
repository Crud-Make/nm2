package segredo

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
)

// textoEntreAspas é o valor de um campo do JSON, com os escapes dele.
var textoEntreAspas = regexp.MustCompile(`"(?:[^"\\]|\\.)*"`)

// trocarNoJSON lê cada campo sem os escapes ("\n", "\"", "\u003c"): só assim a linha, a coluna e a etiqueta aparecem. O
// JSON dentro de outro JSON sai pelo mesmo caminho.
func trocarNoJSON(texto string) string {
	return textoEntreAspas.ReplaceAllStringFunc(texto, func(bruto string) string {
		var s string
		if !strings.Contains(bruto, `\`) || json.Unmarshal([]byte(bruto), &s) != nil {
			return bruto
		}
		limpo := Trocar(s)
		if limpo == s {
			return bruto
		}
		var b bytes.Buffer
		e := json.NewEncoder(&b)
		e.SetEscapeHTML(false) // "<" continua legível na busca
		if e.Encode(limpo) != nil {
			return Marca
		}
		return strings.TrimSuffix(b.String(), "\n")
	})
}
