package fatos

// conhecido é o que as evidências escolhidas permitem citar na interpretação: IDs de item, rótulos (grupo, filtro,
// valor, candidato, responsável, texto de campo) e os títulos, que só servem para achar cópia.
type conhecido struct {
	ids     map[string]bool
	rotulos [][]string
	titulos [][]string
}

func novoConhecido(evs []Evidencia) *conhecido {
	c := &conhecido{ids: map[string]bool{}}
	for _, e := range evs {
		for _, f := range e.Filtros {
			c.somar(f.Dimensao)
			c.somar(f.Valores...)
		}
		for _, g := range e.Grupos {
			c.somar(g.Rotulo)
		}
		for _, d := range e.Valores {
			c.somar(d.Nome)
			c.somar(d.Valores...)
		}
		c.somar(e.Candidatos...)
		for _, it := range e.Itens {
			c.somarItem(it)
		}
	}
	return c
}

func (c *conhecido) somarItem(it Item) {
	if ns := normas(it.ID); len(ns) == 1 {
		c.ids[ns[0]] = true
	}
	if it.Titulo != nil {
		c.titulos = append(c.titulos, normas(*it.Titulo))
	}
	for _, campo := range it.Campos {
		c.somar(campo.Lista...)
		if campo.Estado == EstadoPreenchido && campo.Texto != nil {
			c.somar(*campo.Texto)
		}
	}
}

func (c *conhecido) somar(rs ...string) {
	for _, r := range rs {
		if ns := normas(r); len(ns) > 0 {
			c.rotulos = append(c.rotulos, ns)
		}
	}
}

// rotulo diz se a sequência aparece seguida dentro de algum rótulo.
func (c *conhecido) rotulo(seq []string) bool {
	for _, r := range c.rotulos {
		if contemSequencia(r, seq) {
			return true
		}
	}
	return false
}
