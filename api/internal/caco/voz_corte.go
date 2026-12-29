package caco

import "strings"

const (
	fechoConteudo = "\n</conteudo>"
	// avisoCorte vai fora do <conteudo>, onde ordem não vale.
	avisoCorte = "\nEste resultado foi cortado: há mais do que está acima. Diga isso à pessoa e ofereça ver o resto no chat; não conclua que o que falta não existe."
)

// Cortar limita o texto que a voz recebe e diz ao modelo que há mais; o corte não deixa o delimitador aberto.
func Cortar(texto string, maximo int) string {
	r := []rune(texto)
	if len(r) <= maximo {
		return texto
	}
	texto = string(r[:maximo]) + "…"
	if strings.LastIndex(texto, "<conteudo") > strings.LastIndex(texto, fechoConteudo) {
		texto += fechoConteudo
	}
	return texto + avisoCorte
}
