// Package advocacia traz as instruções prontas do nicho de escritório de advocacia (spec 018, cenário 26).
package advocacia

import (
	_ "embed" // as instruções vêm no binário
	"strings"
)

var (
	// Atendimento são as instruções do papel que conversa com o cliente.
	//
	//go:embed atendimento.md
	Atendimento string

	// Operador são as instruções do papel que organiza a ficha (resumo, compromissos, nome).
	//
	//go:embed operador.md
	Operador string

	//go:embed palavras.txt
	palavras string
)

// Palavras devolve, uma por linha do arquivo, as expressões que passam a conversa ao advogado sem modelo.
func Palavras() []string {
	var ps []string
	for l := range strings.Lines(palavras) {
		if l = strings.TrimSpace(l); l != "" {
			ps = append(ps, l)
		}
	}
	return ps
}
