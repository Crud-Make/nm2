package registros

import (
	"strings"
	"testing"
)

// P0.1, lacuna achada pela auditoria do P0: a recusa "Sem informação" de uma base não nega o valor que
// valores_dos_filtros de outra base trouxe no mesmo pedido; a montada lista os valores lidos e a recusa com a base.

const recusaTrabalhistaAtual = `Sem informação: não há a lista "Trabalhista" nos registros que você pode ver (base atual).`

// Admin: valores da base histórica trazem a lista Trabalhista; a contagem dela na base atual volta "Sem informação".
func TestMontar_ValoresDeOutraBaseDesmentemARecusa(t *testing.T) {
	a := novoAmbiente(t)
	got, _ := a.perguntar(t, a.admin, "quantas tarefas tem a lista Trabalhista?",
		chamar(ValoresDosFiltros.Nome, `{"entidade":"clickup_tarefa"}`),
		chamar(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","base":"atual","filtros":{"listas":["Trabalhista"]}}`),
		texto("A lista Trabalhista tem 3 tarefas."))
	if !strings.HasPrefix(got, FraseValoresListados) || !strings.Contains(got, "- Listas (base histórica): ") ||
		!strings.Contains(got, "Trabalhista;") && !strings.Contains(got, "Trabalhista\n") ||
		!strings.Contains(got, recusaTrabalhistaAtual) || strings.Contains(got, "3") {
		t.Fatalf("a recusa da base atual negou a lista que a histórica trouxe, ou sem a base:\n%s", got)
	}
}

// Negativo: sem leitura que traga a Trabalhista (valores só da base atual), a ausência sai com a base.
func TestMontar_SemLeituraQueTragaOValorAAusenciaDizABase(t *testing.T) {
	a := novoAmbiente(t)
	got, _ := a.perguntar(t, a.admin, "quantas tarefas tem a lista Trabalhista?",
		chamar(ValoresDosFiltros.Nome, `{"entidade":"clickup_tarefa","base":"atual"}`),
		chamar(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","base":"atual","filtros":{"listas":["Trabalhista"]}}`),
		texto("A lista Trabalhista tem 3 tarefas."))
	if got != recusaTrabalhistaAtual {
		t.Fatalf("a ausência sem valor que a desminta devia sair só, com a base:\n%s", got)
	}
}
