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

	// Leitor são as instruções do papel que lê cada movimentação de processo (spec 026, parte E).
	//
	//go:embed leitor.md
	Leitor string

	// AvisoCliente é o convite que fecha o aviso de movimentação ao cliente (spec 026, cenário 31).
	//
	//go:embed aviso_cliente.md
	AvisoCliente string

	// AgenteCriado é a versão 1 das instruções de todo agente que o escritório cria (spec 029, cenário 1).
	//
	//go:embed agente_criado.md
	AgenteCriado string

	// Ligacao é o público do parecer de ligação; o núcleo do prompt fica no módulo ligacao (spec 050, item 5).
	//
	//go:embed ligacao.md
	Ligacao string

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
