package fatos

import (
	"fmt"
	"slices"
)

// Opcoes é o que a composição precisa de quem chama: o papel para o rodapé e o formatador já com vocabulário e semente.
type Opcoes struct {
	Admin   bool
	Semente string // a semente que o Formatar de quem chama usa; a composição em si não varia
	// Formatar escreve os fatos de uma evidência com os campos pedidos (em produção, o Formatar do pacote).
	Formatar func(Evidencia, []string) []Fato
}

// composicao é o estado de uma chamada de Compor: as evidências em ordem de N e o que foi anotado.
type composicao struct {
	todas []Evidencia
	porN  map[int]Evidencia
	v     Vocabulario
	o     Opcoes
	anots []Anotacao
}

// Compor escreve a resposta final: os fatos de cada parte com o [n] dela, a frase do modelo de interpretação com o rótulo do
// código, os avisos e o rodapé "Fontes:". r nil é o fallback: todas as evidências viram fatos, na ordem de N.
func Compor(evs []Evidencia, r *Resposta, v Vocabulario, o Opcoes) (string, []Anotacao) {
	c := &composicao{v: v, o: o, porN: map[int]Evidencia{}}
	c.indexar(evs)
	if len(c.todas) == 0 || o.Formatar == nil {
		c.anotar("nada_a_compor", "sem evidência ou sem formatador")
		return "", c.anots
	}
	partes, campos, interp := c.escolher(r)
	partes = c.completar(c.filtrarSeguranca(partes))
	if len(partes) == 0 {
		c.anotar("nada_a_compor", "nenhuma parte sobrou")
		return "", c.anots
	}
	return c.escrever(partes, campos, interp), c.anots
}

func (c *composicao) anotar(motivo, detalhe string) {
	c.anots = append(c.anots, Anotacao{Motivo: motivo, Detalhe: detalhe})
}

// indexar ordena por N; N repetido fica com a primeira evidência, porque o [n] precisa apontar para uma só.
func (c *composicao) indexar(evs []Evidencia) {
	ordenadas := slices.Clone(evs)
	slices.SortStableFunc(ordenadas, func(a, b Evidencia) int { return a.N - b.N })
	for _, e := range ordenadas {
		if _, ok := c.porN[e.N]; ok {
			c.anotar("evidencia_repetida", fmt.Sprint(e.N))
			continue
		}
		c.porN[e.N] = e
		c.todas = append(c.todas, e)
	}
}

// escolher lê o ato do modelo: esclarecer com candidato válido, ou as fontes válidas; sem nada válido, fallback.
func (c *composicao) escolher(r *Resposta) ([]Evidencia, []string, *Interpretacao) {
	if r == nil {
		c.anotar("fallback", "sem resposta válida do modelo")
		return c.todas, nil, nil
	}
	fontes := c.fontesValidas(r.Fontes)
	switch r.Ato {
	case AtoEsclarecer:
		if amb := c.esclarecimento(r.Candidatos); len(amb) > 0 {
			return amb, nil, nil
		}
		c.anotar("esclarecer_sem_candidato", "virou responder")
	case AtoRecusar:
		if !slices.ContainsFunc(fontes, func(e Evidencia) bool { return e.Recusa != nil }) {
			c.anotar("recusa_sem_evidencia", "o modelo não cria recusa")
		}
	case AtoResponder:
	default:
		c.anotar("ato_invalido", "virou responder")
	}
	if len(fontes) == 0 {
		c.anotar("fallback", "nenhuma fonte válida")
		return c.todas, r.Campos, nil
	}
	return fontes, r.Campos, r.Interpretacao
}

// fontesValidas guarda os [n] que existem, sem repetir, na ordem do modelo.
func (c *composicao) fontesValidas(ns []int) []Evidencia {
	var fontes []Evidencia
	vistos := map[int]bool{}
	for _, n := range ns {
		e, ok := c.porN[n]
		switch {
		case !ok:
			c.anotar("fonte_inexistente", fmt.Sprint(n))
		case vistos[n]:
			c.anotar("fonte_repetida", fmt.Sprint(n))
		default:
			vistos[n] = true
			fontes = append(fontes, e)
		}
	}
	return fontes
}
