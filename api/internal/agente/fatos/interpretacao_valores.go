package fatos

// conectivos não identificam valor nenhum: o primeiro ou o último termo de "em andamento" não vale sozinho.
var conectivos = conjunto("a", "o", "as", "os", "um", "uma", "e", "em", "no", "na", "nos", "nas", "de", "da", "do",
	"das", "dos", "ao", "aos", "para", "pra", "com", "por", "se", "ou", "sem")

// foraDasEvidencias guarda, já normalizados, os valores conhecidos do domínio (nomes de pessoa, status, prioridades,
// qualquer valor que o adaptador passar) que nenhuma evidência escolhida traz. De cada valor com mais de uma palavra
// ficam de fora também o primeiro termo e o último (sobrenome, com três letras ou mais) quando são únicos naquela
// posição entre os conhecidos: sozinhos, ainda identificam o valor ("o bruno", "o lima").
func (c *conhecido) foraDasEvidencias(conhecidos []string) {
	primeiros, ultimos := map[string]int{}, map[string]int{}
	var todos [][]string
	for _, v := range conhecidos {
		if ns := normas(v); len(ns) > 0 {
			todos = append(todos, ns)
			primeiros[ns[0]]++
			ultimos[ns[len(ns)-1]]++
		}
	}
	for _, ns := range todos {
		if c.rotulo(ns) {
			continue
		}
		c.valoresFora = append(c.valoresFora, ns)
		if len(ns) < 2 {
			continue
		}
		if p := ns[:1]; primeiros[p[0]] == 1 && !conectivos[p[0]] && !c.rotulo(p) {
			c.valoresFora = append(c.valoresFora, p)
		}
		if u := ns[len(ns)-1:]; ultimos[u[0]] == 1 && len([]rune(u[0])) >= 3 && !conectivos[u[0]] && !c.rotulo(u) {
			c.valoresFora = append(c.valoresFora, u)
		}
	}
}

// conferirConhecidos: um valor conhecido fora das evidências escolhidas reprova em qualquer caixa e sem acento ("bruno
// lima", "aguardando perícia"), porque a regra de maiúscula só vê o que está escrito como nome.
func conferirConhecidos(ts []termoLido, c *conhecido) string {
	if len(c.valoresFora) == 0 {
		return ""
	}
	texto := make([]string, len(ts))
	for k, t := range ts {
		texto[k] = t.norm
	}
	for _, v := range c.valoresFora {
		if contemSequencia(texto, v) {
			return MotivoNomeFora
		}
	}
	return ""
}
