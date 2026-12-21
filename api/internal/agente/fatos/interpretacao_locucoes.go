package fatos

import (
	"strings"
	"unicode"
)

// conferirLocucoes: o que só se vê em mais de um termo ou por prefixo. Ausência por família ("desprovida", "órfã") e
// "não conta com"; situação de prazo ("fora do prazo", "dentro do prazo", "no prazo"), que só o código calcula.
func conferirLocucoes(ts []termoLido, _ *conhecido) string {
	norma := func(k int) string {
		if k >= 0 && k < len(ts) {
			return ts[k].norm
		}
		return ""
	}
	for k, t := range ts {
		if ausenciaPorPrefixo(t.norm) {
			return MotivoAusencia
		}
		if t.norm == "nao" && (norma(k+1) == "conta" || norma(k+1) == "contam") && norma(k+2) == "com" {
			return MotivoAusencia
		}
		if (t.norm == "prazo" || t.norm == "prazos") && situacaoDePrazo(norma(k-2), norma(k-1)) {
			return MotivoData
		}
	}
	return ""
}

func ausenciaPorPrefixo(termo string) bool {
	for _, p := range prefixosAusencia {
		if strings.HasPrefix(termo, p) {
			return true
		}
	}
	return false
}

// situacaoDePrazo: os dois termos antes de "prazo" dizem se está nele ou fora dele.
func situacaoDePrazo(antes2, antes1 string) bool {
	if antes1 == "no" || antes1 == "nos" {
		return true
	}
	return (antes1 == "do" || antes1 == "dos") && (antes2 == "fora" || antes2 == "dentro")
}

// sinaisComuns: símbolos (classes So, Sk e Sm) que um texto em português usa sem carregar dado. Fora deles, símbolo
// reprova: emoji ("🔟"), seta ou sinal matemático podem dizer número ou estado sem letra nem algarismo.
const sinaisComuns = "+=<>~^`´¨|"

// simboloProibido diz se a runa é símbolo fora de sinaisComuns.
func simboloProibido(r rune) bool {
	return unicode.In(r, unicode.So, unicode.Sk, unicode.Sm) && !strings.ContainsRune(sinaisComuns, r)
}
