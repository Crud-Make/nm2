package fatos

// foraDasEvidencias são os nomes conhecidos do tenant que nenhuma evidência escolhida traz, já normalizados; e os
// primeiros nomes que identificam sozinhos uma pessoa (únicos entre os conhecidos) e também ficam de fora.
func (c *conhecido) foraDasEvidencias(conhecidos []string) {
	primeiros := map[string]int{}
	var todos [][]string
	for _, n := range conhecidos {
		if ns := normas(n); len(ns) > 0 {
			todos = append(todos, ns)
			primeiros[ns[0]]++
		}
	}
	for _, ns := range todos {
		if c.rotulo(ns) {
			continue
		}
		c.nomesFora = append(c.nomesFora, ns)
		if len(ns) > 1 && primeiros[ns[0]] == 1 && !c.rotulo(ns[:1]) {
			c.nomesFora = append(c.nomesFora, ns[:1])
		}
	}
}

// conferirConhecidos: um nome do tenant fora das evidências escolhidas reprova em qualquer caixa e sem acento ("bruno
// lima"), porque a regra de maiúscula só vê o nome escrito como nome.
func conferirConhecidos(ts []termoLido, c *conhecido) string {
	if len(c.nomesFora) == 0 {
		return ""
	}
	texto := make([]string, len(ts))
	for k, t := range ts {
		texto[k] = t.norm
	}
	for _, n := range c.nomesFora {
		if contemSequencia(texto, n) {
			return MotivoNomeFora
		}
	}
	return ""
}
