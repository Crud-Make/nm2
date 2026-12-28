package registros

import (
	"regexp"
	"strconv"
	"strings"
)

// reQtdResponsaveis: "dois responsáveis", "2 responsaveis", "um responsável" no texto normalizado.
var reQtdResponsaveis = regexp.MustCompile(`\b` + reNumero + `\s+responsave(?:l|is)\b`)

// semQtdResponsaveis tira da frase a quantidade de responsáveis que é o tamanho da lista de responsáveis do item
// citado na frase, ou do único item devolvido; quantidade que não bate com nenhum é falha (não vira contagem).
func semQtdResponsaveis(f string, c *colhido) (string, bool) {
	ok := true
	f = reQtdResponsaveis.ReplaceAllStringFunc(f, func(m string) string {
		s := reQtdResponsaveis.FindStringSubmatch(m)[1]
		n, valido := deExtenso(s)
		if !valido {
			x, err := strconv.Atoi(strings.ReplaceAll(s, ".", ""))
			n, valido = x, err == nil
		}
		if !valido || !qtdDeResponsaveisDevolvida(f, n, c) {
			ok = false
		}
		return " "
	})
	return f, ok
}

// qtdDeResponsaveisDevolvida: n é o tamanho da lista de um item citado na frase, ou do único item devolvido.
func qtdDeResponsaveisDevolvida(f string, n int, c *colhido) bool {
	if len(c.qtdResponsaveis) == 1 {
		for _, q := range c.qtdResponsaveis {
			return q == n
		}
	}
	for id, q := range c.qtdResponsaveis {
		if q == n && semPalavra(f, id) != f { // o ID aparece como palavra na frase
			return true
		}
	}
	return false
}
