package fatos

import (
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// lerAto confere o ato contra as evidências: o modelo não cria recusa nem candidato, e só esclarece o que uma
// ferramenta devolveu como ambiguidade ou como valores.
func lerAto(r Resposta, candidatos []string, evs []Evidencia, an []Anotacao) (Resposta, []Anotacao) {
	if r.Ato != AtoEsclarecer && len(candidatos) > 0 {
		an = append(an, Anotacao{Motivo: "candidatos_fora_de_esclarecer"})
	}
	switch r.Ato {
	case AtoEsclarecer:
		validos := candidatosValidos(evs)
		if len(validos) == 0 {
			r.Ato = AtoResponder
			return r, append(an, Anotacao{Motivo: "esclarecer_sem_ambiguidade"})
		}
		r.Candidatos, an = lerCandidatos(candidatos, validos, an)
	case AtoRecusar:
		recusas := recusasDe(evs)
		if len(recusas) == 0 {
			r.Ato = AtoResponder
			return r, append(an, Anotacao{Motivo: "recusa_inventada"})
		}
		if !slices.ContainsFunc(r.Fontes, func(n int) bool { return slices.Contains(recusas, n) }) {
			r.Fontes = append(r.Fontes, recusas...)
			an = append(an, Anotacao{Motivo: "recusa_acrescentada"})
		}
		r, an = recusaComParteValida(r, evs, an)
	}
	return r, an
}

// recusaComParteValida: a recusa não apaga a consulta válida do turno, que entra com o [n] dela; recusa por papel
// vence o pedido inteiro, e a parte da base negada sai depois em Compor (filtrarSeguranca).
func recusaComParteValida(r Resposta, evs []Evidencia, an []Anotacao) (Resposta, []Anotacao) {
	var validas []int
	for _, e := range evs {
		if e.Recusa != nil && e.Recusa.PorPapel {
			return r, an
		}
		if e.Recusa == nil && slices.Contains([]string{TipoContagem, TipoLista, TipoValores}, e.Tipo) {
			validas = append(validas, e.N)
		}
	}
	if len(validas) == 0 {
		return r, an
	}
	for _, n := range validas {
		if !slices.Contains(r.Fontes, n) {
			r.Fontes = append(r.Fontes, n)
		}
	}
	slices.Sort(r.Fontes)
	r.Ato = AtoResponder
	return r, append(an, Anotacao{Motivo: "recusar_com_parte_valida"})
}

// candidatosValidos: o que as evidências de ambiguidade e de valores devolveram, pela forma normalizada.
func candidatosValidos(evs []Evidencia) map[string]string {
	m := map[string]string{}
	somar := func(vs []string) {
		for _, v := range vs {
			if k := strings.Join(normas(v), " "); k != "" {
				if _, ja := m[k]; !ja {
					m[k] = v
				}
			}
		}
	}
	for _, e := range evs {
		switch e.Tipo {
		case TipoAmbiguidade:
			somar(e.Candidatos)
		case TipoValores:
			for _, d := range e.Valores {
				somar(d.Valores)
			}
		}
	}
	return m
}

// lerCandidatos troca cada candidato pela grafia da evidência; inventado sai (o detalhe é a posição, não o texto).
func lerCandidatos(pedidos []string, validos map[string]string, an []Anotacao) ([]string, []Anotacao) {
	var out []string
	for i, c := range pedidos {
		v, ok := validos[strings.Join(normas(c), " ")]
		switch {
		case !ok:
			an = append(an, Anotacao{Motivo: "candidato_inventado", Detalhe: strconv.Itoa(i)})
		case !slices.Contains(out, v):
			out = append(out, v)
		}
	}
	return out, an
}

func recusasDe(evs []Evidencia) []int {
	var ns []int
	for _, e := range evs {
		if e.Recusa != nil {
			ns = append(ns, e.N)
		}
	}
	return ns
}

// lerInterpretacao é a leitura estrutural: modelo fora da lista ou fonte fora das escolhidas tira a interpretação.
func lerInterpretacao(i Interpretacao, fontes []int, an []Anotacao) (*Interpretacao, []Anotacao) {
	motivo := ""
	switch {
	case !slices.Contains(modelos, i.Modelo):
		motivo = "modelo"
	case !slices.Contains(fontes, i.Fonte):
		motivo = "fonte"
	}
	if motivo != "" {
		return nil, append(an, Anotacao{Motivo: "interpretacao_removida", Detalhe: motivo})
	}
	return &i, an
}

// normas devolve as palavras e números de um texto, minúsculos e sem acento: é a forma de comparar candidatos.
func normas(s string) []string {
	t := transform.Chain(norm.NFKD, runes.Remove(runes.In(unicode.Mn)), runes.Remove(runes.In(unicode.Cf)))
	if out, _, err := transform.String(t, s); err == nil {
		s = out
	}
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
}
