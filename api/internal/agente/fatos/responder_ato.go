package fatos

import (
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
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
	}
	return r, an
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

// lerInterpretacao: tipo fora da lista, texto acima de 400 caracteres ou reprovado na conferência tira a
// interpretação inteira (nunca cortada); os fatos ficam.
func lerInterpretacao(i Interpretacao, esc []Evidencia, an []Anotacao, conhecidos []string) (*Interpretacao, []Anotacao) {
	motivo := ""
	switch {
	case i.Tipo != InterpretacaoLeitura && i.Tipo != InterpretacaoSugestao:
		motivo = "tipo"
	case utf8.RuneCountInString(strings.TrimSpace(i.Texto)) > limiteTexto:
		motivo = MotivoLonga
	default:
		if ok, m := ConferirInterpretacao(i, esc, conhecidos...); !ok {
			motivo = m
		}
	}
	if motivo != "" {
		return nil, append(an, Anotacao{Motivo: "interpretacao_removida", Detalhe: motivo})
	}
	i.Texto = tirarRotulo(strings.TrimSpace(i.Texto))
	return &i, an
}

// tirarRotulo: o rótulo é do código; o que o modelo escreveu sai para não sair dobrado.
func tirarRotulo(s string) string {
	for _, r := range []string{"Leitura:", "Sugestão:", "Sugestao:"} {
		if len(s) > len(r) && strings.EqualFold(s[:len(r)], r) {
			return strings.TrimSpace(s[len(r):])
		}
	}
	return s
}
