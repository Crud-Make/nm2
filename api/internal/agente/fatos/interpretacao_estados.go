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

// verbosDeEstado: radicais de verbo que dizem estado; casam também conjugados ("concluiu", "resolvemos", "pagou",
// "está regularizado"), porque a forma verbal afirma o mesmo fato que o particípio.
var verbosDeEstado = []string{"conclu", "resolv", "finaliz", "encerr", "cancel", "arquiv", "termin", "cumpr", "realiz",
	"execut", "fech", "aprov", "quit", "liquid", "pag", "regulariz", "solucion", "san", "atend", "entreg"}

// fimDeEstado: flexões de gênero e número e as formas verbais que dizem estado ("aguardando", "aguardam").
var fimDeEstado = []string{"o", "a", "os", "as", "e", "es", "ando", "am", "ado", "ada", "ados", "adas"}

// fimDeVerbo: presente, pretérito, futuro e particípio, já sem acento ("pagará" vira "pagara").
var fimDeVerbo = []string{"ou", "iu", "eu", "ei", "amos", "emos", "imos", "aram", "eram", "iram", "ara", "era", "ira",
	"ido", "ida", "idos", "idas", "em", "endo", "indo"}

// formasDeEstado expande cada radical nas flexões de fimDeEstado e os radicais de verbo também em fimDeVerbo; o
// radical guardado é a família ("concluid" e "conclu" são a mesma), para o status "concluída" deixar passar
// "concluiu". Os termos sem essa flexão entram à parte, com o próprio termo como radical.
func formasDeEstado(radicais ...string) map[string]string {
	m := map[string]string{}
	for _, r := range radicais {
		for _, fim := range fimDeEstado {
			m[r+fim] = familia(r)
		}
	}
	for _, r := range verbosDeEstado {
		for _, fim := range append(fimDeEstado, fimDeVerbo...) {
			m[r+fim] = r
		}
	}
	for _, t := range []string{"pendente", "andamento", "inadimplente", "rascunho", "ok"} {
		m[t], m[t+"s"] = t, t
	}
	return m
}

// familia tira o "ad"/"id" do radical de particípio regular: "finalizad" e o verbo "finaliz" são o mesmo estado.
func familia(r string) string {
	if n := len(r); n > 4 && (strings.HasSuffix(r, "ad") || strings.HasSuffix(r, "id")) {
		return r[:n-2]
	}
	return r
}

// termosDePrioridade: prioridade e urgência são valor de campo; sem o campo preenchido numa escolhida, afirmariam um
// fato ("é de alta prioridade" com a prioridade nula). Um rótulo escolhido com o mesmo termo ("urgente") também vale.
var termosDePrioridade = conjunto("prioridade", "prioridades", "prioritaria", "prioritarias", "prioritario",
	"prioritarios", "urgente", "urgentes", "urgencia", "urgencias")

// conferirEstados: termo de estado cujo radical nenhum rótulo escolhido tem reprova, como a data; termo de prioridade
// sem o campo nas escolhidas também.
func conferirEstados(ts []termoLido, c *conhecido) string {
	for k, t := range ts {
		if r, ok := termosDeEstado[t.norm]; ok && !c.estado(r) {
			return MotivoEstado
		}
		if t.norm == "ordem" && k > 0 && ts[k-1].norm == "em" && !c.rotulo([]string{"em", "ordem"}) {
			return MotivoEstado // "está em ordem": estado sem evidência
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
