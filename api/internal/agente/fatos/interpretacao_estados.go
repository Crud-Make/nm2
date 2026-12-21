package fatos

// termosDeEstado: termos de estado ou situação de um registro, neutros de domínio (jurídico, comercial, financeiro), cada
// forma ligada ao radical dela. A interpretação só cita um estado que veio nas evidências escolhidas, em qualquer
// gênero ou número ("concluídas" passa com o status "concluída"); fora delas, afirmaria um fato sem evidência.
var termosDeEstado = formasDeEstado(
	"concluid", "abert", "arquivad", "cancelad", "atrasad", "vencid", "pag", "encerrad", "suspens", "finalizad",
	"fechad", "resolvid", "quitad", "aprovad", "reprovad", "rejeitad", "bloquead", "iniciad", "expirad", "ativ",
	"inativ", "interrompid", "paralisad", "baixad", "extint", "deferid", "indeferid", "liquidad",
	"estornad", "ganh", "perdid",
)

// formasDeEstado expande cada radical em masculino, feminino, singular e plural; os termos sem essa flexão entram
// à parte, com o próprio termo como radical.
func formasDeEstado(radicais ...string) map[string]string {
	m := map[string]string{}
	for _, r := range radicais {
		for _, fim := range []string{"o", "a", "os", "as"} {
			m[r+fim] = r
		}
	}
	for _, t := range []string{"pendente", "andamento", "inadimplente", "entregue", "rascunho"} {
		m[t], m[t+"s"] = t, t
	}
	return m
}

// conferirEstados: termo de estado cujo radical nenhum rótulo escolhido tem reprova, como a data.
func conferirEstados(ts []termoLido, c *conhecido) string {
	for _, t := range ts {
		r, ok := termosDeEstado[t.norm]
		if ok && !c.estado(r) {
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
