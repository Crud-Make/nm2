package conhecimento

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// Tamanho dos trechos (spec 022, cenário 2).
const (
	trechoMaximo = 1500
	sobreposicao = 200
)

var (
	paragrafos = regexp.MustCompile(`\n\s*\n`)
	// fimDeFrase corta depois de . ! ? seguidos de espaço, mantendo a pontuação na frase.
	fimDeFrase = regexp.MustCompile(`[.!?…]+\s+`)
)

// dividirDocumento divide por parágrafo e, no parágrafo longo, por frase; trechos de até maximo caracteres,
// cada um começando com até 200 caracteres do fim do anterior.
func dividirDocumento(texto string, maximo int) []string {
	unidades := unidadesDe(texto, maximo-sobreposicao-1) // cabe a cauda, a quebra de linha e a unidade
	var trechos []string
	var atual strings.Builder
	for _, u := range unidades {
		if atual.Len() > 0 && utf8.RuneCountInString(atual.String())+1+utf8.RuneCountInString(u) > maximo {
			trechos = append(trechos, atual.String())
			atual.Reset()
			atual.WriteString(cauda(trechos[len(trechos)-1]))
		}
		if atual.Len() > 0 {
			atual.WriteString("\n")
		}
		atual.WriteString(u)
	}
	if atual.Len() > 0 {
		trechos = append(trechos, atual.String())
	}
	return trechos
}

// unidadesDe devolve parágrafos, quebrando em frases (e, em último caso, a cada limite caracteres) o que não cabe.
func unidadesDe(texto string, limite int) []string {
	var unidades []string
	for _, p := range paragrafos.Split(strings.ReplaceAll(texto, "\r\n", "\n"), -1) {
		p = strings.TrimSpace(p)
		switch {
		case p == "":
		case utf8.RuneCountInString(p) <= limite:
			unidades = append(unidades, p)
		default:
			for _, f := range frases(p) {
				unidades = append(unidades, cortar(f, limite)...)
			}
		}
	}
	return unidades
}

// frases separa o parágrafo depois de cada pontuação final.
func frases(p string) []string {
	var saida []string
	inicio := 0
	for _, fim := range fimDeFrase.FindAllStringIndex(p, -1) {
		saida = append(saida, strings.TrimSpace(p[inicio:fim[1]]))
		inicio = fim[1]
	}
	if resto := strings.TrimSpace(p[inicio:]); resto != "" {
		saida = append(saida, resto)
	}
	return saida
}

// cortar quebra a frase sem pontuação a cada limite caracteres.
func cortar(f string, limite int) []string {
	r := []rune(f)
	var saida []string
	for len(r) > limite {
		saida = append(saida, string(r[:limite]))
		r = r[limite:]
	}
	return append(saida, string(r))
}

// cauda são os últimos 200 caracteres do trecho, começando numa palavra inteira quando dá.
func cauda(trecho string) string {
	r := []rune(trecho)
	if len(r) <= sobreposicao {
		return trecho
	}
	c := string(r[len(r)-sobreposicao:])
	if i := strings.IndexAny(c, " \n"); i >= 0 && i < len(c)-1 {
		c = c[i+1:]
	}
	return c
}
