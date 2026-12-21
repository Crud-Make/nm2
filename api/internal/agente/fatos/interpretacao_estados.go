package fatos

import "strings"

// termosDeEstado: termos de estado ou situação de um registro, neutros de domínio (jurídico, comercial, financeiro), cada
// forma ligada ao radical dela. A interpretação só cita um estado que veio nas evidências escolhidas, em qualquer
// gênero, número ou forma verbal ("concluídas" passa com o status "concluída"); fora delas, afirmaria um fato sem
// evidência ("já foi feita", "está parada há tempo").
var termosDeEstado = formasDeEstado(
	"concluid", "abert", "arquivad", "cancelad", "atrasad", "vencid", "pag", "encerrad", "suspens", "finalizad",
	"fechad", "resolvid", "quitad", "aprovad", "reprovad", "rejeitad", "bloquead", "iniciad", "expirad", "ativ",
	"inativ", "interrompid", "paralisad", "baixad", "extint", "deferid", "indeferid", "liquidad",
	"estornad", "ganh", "perdid",
	"feit", "terminad", "cumprid", "realizad", "executad", "parad", "travad", "pront", "aguard", "entregu",
	"atendid", "comecad", "esperand",
)

// fimDeEstado: flexões de gênero e número e as formas verbais que dizem estado ("aguardando", "aguardam").
var fimDeEstado = []string{"o", "a", "os", "as", "e", "es", "ando", "am", "ado", "ada", "ados", "adas"}

// formasDeEstado expande cada radical nas flexões de fimDeEstado; os termos sem essa flexão entram à parte, com o
// próprio termo como radical.
func formasDeEstado(radicais ...string) map[string]string {
	m := map[string]string{}
	for _, r := range radicais {
		for _, fim := range fimDeEstado {
			m[r+fim] = r
		}
	}
	for _, t := range []string{"pendente", "andamento", "inadimplente", "rascunho"} {
		m[t], m[t+"s"] = t, t
	}
	return m
}

// termosDePrioridade: prioridade e urgência são valor de campo; sem o campo preenchido numa escolhida, afirmariam um
// fato ("é de alta prioridade" com a prioridade nula). Um rótulo escolhido com o mesmo termo ("urgente") também vale.
var termosDePrioridade = conjunto("prioridade", "prioridades", "prioritaria", "prioritarias", "prioritario",
	"prioritarios", "urgente", "urgentes", "urgencia", "urgencias")

// conferirEstados: termo de estado cujo radical nenhum rótulo escolhido tem reprova, como a data; termo de prioridade
// sem o campo nas escolhidas também.
func conferirEstados(ts []termoLido, c *conhecido) string {
	for _, t := range ts {
		if r, ok := termosDeEstado[t.norm]; ok && !c.estado(r) {
			return MotivoEstado
		}
		if termosDePrioridade[t.norm] && !c.prioridade(t.norm) {
			return MotivoEstado
		}
	}
	return ""
}

// estado diz se algum rótulo das evidências escolhidas tem um termo com este radical de estado.
func (c *conhecido) estado(radical string) bool {
	for _, rot := range c.rotulos {
		for _, t := range rot {
			if r, ok := termosDeEstado[t]; ok && r == radical {
				return true
			}
		}
	}
	return false
}

// prioridade: uma escolhida trouxe preenchido um campo ou dimensão de prioridade, ou um rótulo com o próprio termo.
func (c *conhecido) prioridade(termo string) bool {
	for _, k := range c.campos {
		if strings.HasPrefix(k, "priorid") {
			return true
		}
	}
	return c.rotulo([]string{termo})
}
