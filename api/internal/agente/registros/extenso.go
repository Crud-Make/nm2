package registros

import (
	"slices"
	"strings"
)

// valoresExtenso são as palavras de número em pt-BR, já normalizadas (sem acento), de zero a novecentos.
var valoresExtenso = map[string]int{
	"zero": 0, "um": 1, "uma": 1, "dois": 2, "duas": 2, "tres": 3, "quatro": 4, "cinco": 5, "seis": 6, "sete": 7,
	"oito": 8, "nove": 9, "dez": 10, "onze": 11, "doze": 12, "treze": 13, "quatorze": 14, "catorze": 14, "quinze": 15,
	"dezesseis": 16, "dezessete": 17, "dezoito": 18, "dezenove": 19, "vinte": 20, "trinta": 30, "quarenta": 40,
	"cinquenta": 50, "sessenta": 60, "setenta": 70, "oitenta": 80, "noventa": 90, "cem": 100, "cento": 100,
	"duzentos": 200, "duzentas": 200, "trezentos": 300, "trezentas": 300, "quatrocentos": 400, "quatrocentas": 400,
	"quinhentos": 500, "quinhentas": 500, "seiscentos": 600, "seiscentas": 600, "setecentos": 700, "setecentas": 700,
	"oitocentos": 800, "oitocentas": 800, "novecentos": 900, "novecentas": 900,
}

// palavrasExtenso é a alternativa de regex com as palavras de número, das mais longas às mais curtas.
func palavrasExtenso() string {
	ps := make([]string, 0, len(valoresExtenso))
	for p := range valoresExtenso {
		ps = append(ps, p)
	}
	ordenarPorTamanho(ps)
	return strings.Join(ps, "|")
}

// deExtenso lê "quarenta e duas" como 42 e "mil e duzentas" como 1200 (0 a 999.999, texto normalizado); ok é falso
// se não for número por extenso. "mil" aparece uma vez só, com o multiplicador antes ("dois mil") e o resto depois,
// com ou sem "e" ("mil e duzentas", "mil duzentas e trinta").
func deExtenso(s string) (int, bool) {
	ps := strings.Fields(s)
	i := slices.Index(ps, "mil")
	if i < 0 {
		return ateNovecentos(ps)
	}
	mult, resto := 1, ps[i+1:]
	if i > 0 {
		m, ok := ateNovecentos(ps[:i])
		if !ok || m == 0 {
			return 0, false
		}
		mult = m
	}
	if len(resto) == 0 {
		return mult * 1000, true
	}
	if resto[0] == "e" {
		resto = resto[1:]
	}
	n, ok := ateNovecentos(resto)
	return mult*1000 + n, ok && n > 0
}

// ateNovecentos lê de zero a 999. Cada parte tem de ser menor que a anterior ("cento e vinte e tres"); "vinte e
// trinta" não é número.
func ateNovecentos(ps []string) (int, bool) {
	total, anterior := 0, 1000
	if len(ps)%2 == 0 {
		return 0, false
	}
	for i, p := range ps {
		if i%2 == 1 {
			if p != "e" {
				return 0, false
			}
			continue
		}
		v, ok := valoresExtenso[p]
		if !ok || v >= anterior || (v == 100 && p == "cem" && i > 0) {
			return 0, false
		}
		total, anterior = total+v, v
		if v == 0 && i > 0 {
			return 0, false
		}
	}
	return total, anterior < 1000
}
