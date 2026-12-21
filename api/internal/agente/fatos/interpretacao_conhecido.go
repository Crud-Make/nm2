package fatos

// conhecido é o que as evidências escolhidas permitem citar na interpretação: IDs de item, rótulos (grupo, filtro,
// valor, candidato, responsável, texto de campo) e os títulos, que só servem para achar cópia.
type conhecido struct {
	ids     map[string]bool
	rotulos [][]string
	titulos [][]string
	// ausentes: as chaves cuja ausência uma evidência escolhida provou (lacuna, grupo especial, campo nulo ou lista
	// vazia); só delas a interpretação pode falar ("as tarefas sem responsável").
	ausentes []string
	// valoresFora: valores conhecidos do domínio (e o primeiro e o último termo únicos) que as escolhidas não trazem.
	valoresFora [][]string
	// campos: chaves e dimensões que alguma escolhida trouxe preenchidas; só delas a interpretação fala (prioridade).
	campos []string
}

func novoConhecido(evs []Evidencia) *conhecido {
	c := &conhecido{ids: map[string]bool{}}
	for _, e := range evs {
		c.campo(e.Agrupamento)
		for _, f := range e.Filtros {
			c.campo(f.Dimensao)
			c.somar(f.Dimensao)
			c.somar(f.Valores...)
		}
		for _, g := range e.Grupos {
			c.somar(g.Rotulo)
			if g.Especial != "" {
				c.ausente(e.Agrupamento)
			}
		}
		for _, l := range e.Lacunas {
			c.ausente(l.Campo)
		}
		for _, d := range e.Valores {
			c.campo(d.Nome)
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
	for chave, campo := range it.Campos {
		if campo.Estado == EstadoNulo || campo.Estado == EstadoListaVazia {
			c.ausente(chave)
		}
		c.somar(campo.Lista...)
		if campo.Estado == EstadoPreenchido {
			c.campo(chave)
		}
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

func (c *conhecido) campo(chave string) {
	c.campos = append(c.campos, normas(chave)...)
}

func (c *conhecido) ausente(chave string) {
	c.ausentes = append(c.ausentes, normas(chave)...)
}

// provada: o termo depois de "sem" é uma chave de ausência provada; singular e plural se casam pelo radical
// ("responsavel" e "responsaveis"), comparado por prefixo comum, sem expressão regular.
func (c *conhecido) provada(termo string) bool {
	for _, a := range c.ausentes {
		n := min(len(a), len(termo), radical)
		if n >= 4 && a[:n] == termo[:n] {
			return true
		}
	}
	return false
}

// radical: letras que bastam para casar singular e plural das chaves de campo.
const radical = 6
