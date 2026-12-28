package captacao

import (
	"regexp"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/contato"
)

var naoDigito = regexp.MustCompile(`\D`)

// normalizarTelefone devolve só dígitos com DDI; celular BR sempre com o 9º dígito (regra do nm-connect:
// fixo e número de fora ficam como chegaram). Vazio quando não é um telefone aproveitável.
func normalizarTelefone(bruto string) string {
	bruto = strings.TrimSpace(bruto)
	d := naoDigito.ReplaceAllString(bruto, "")
	switch {
	case strings.HasPrefix(bruto, "+"):
		if len(d) < 8 || len(d) > 15 {
			return ""
		}
	case (len(d) == 12 || len(d) == 13) && strings.HasPrefix(d, "55"):
	case len(d) == 10 || len(d) == 11:
		d = "55" + d
	default:
		return ""
	}
	return contato.ComNonoDigito(d)
}
