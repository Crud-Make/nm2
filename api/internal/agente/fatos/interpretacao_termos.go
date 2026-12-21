package fatos

import (
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// termoLido é uma palavra ou número da interpretação, já sem acento e com o que a conferência precisa saber dela.
type termoLido struct {
	norm      string // minúsculo, sem acento
	maiuscula bool   // começa com maiúscula
	inicio    bool   // primeira palavra de uma frase ou de uma linha
	numero    bool   // tem algarismo (inclui ², ½ e algarismos de outras escritas)
	latino    bool   // só letras latinas: outra escrita esconde palavra proibida (о cirílico em "nenhum")
	colado    bool   // o próximo termo vem só depois de espaço, sem pontuação no meio
	seguinte  rune   // primeiro sinal depois do termo, 0 se só espaço até o próximo
}

// limparTexto decompõe (NFKD: "５" vira "5", "é" vira "e" + acento), tira os acentos e os caracteres invisíveis de
// formatação, que separariam ou esconderiam palavras ("na\u200bo há").
func limparTexto(s string) string {
	t := transform.Chain(norm.NFKD, runes.Remove(runes.In(unicode.Mn)), runes.Remove(runes.In(unicode.Cf)))
	out, _, err := transform.String(t, s)
	if err != nil {
		return s
	}
	return out
}

// termosDe separa o texto em palavras e números por classe Unicode, sem expressão regular: letra e algarismo
// formam termo; o resto é separador. Ponto, exclamação, interrogação e quebra de linha abrem frase nova.
func termosDe(s string) []termoLido {
	var ts []termoLido
	var atual []rune
	frase := true
	fechar := func() {
		if len(atual) == 0 {
			return
		}
		ts = append(ts, novoTermo(atual, frase))
		atual, frase = atual[:0], false
	}
	for _, r := range limparTexto(s) {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			atual = append(atual, r)
			continue
		}
		fechar()
		if n := len(ts); n > 0 && !unicode.IsSpace(r) && ts[n-1].seguinte == 0 {
			ts[n-1].seguinte = r
		}
		if r == '.' || r == '!' || r == '?' || r == '\n' {
			frase = true
		}
	}
	fechar()
	for i := range ts {
		ts[i].colado = i+1 < len(ts) && ts[i].seguinte == 0 && !ts[i+1].inicio
	}
	return ts
}

func novoTermo(rs []rune, inicio bool) termoLido {
	t := termoLido{inicio: inicio, latino: true, maiuscula: unicode.IsUpper(rs[0]) || unicode.IsTitle(rs[0])}
	var b strings.Builder
	for _, r := range rs {
		if unicode.IsNumber(r) {
			t.numero = true
		}
		if unicode.IsLetter(r) && !unicode.Is(unicode.Latin, r) {
			t.latino = false
		}
		b.WriteRune(unicode.ToLower(r))
	}
	t.norm = b.String()
	return t
}

// normas devolve só as formas normalizadas dos termos de um texto (rótulos e títulos das evidências).
func normas(s string) []string {
	ts := termosDe(s)
	out := make([]string, len(ts))
	for i, t := range ts {
		out[i] = t.norm
	}
	return out
}

// contemSequencia diz se seq aparece seguida, termo a termo, dentro de todo.
func contemSequencia(todo, seq []string) bool {
	if len(seq) == 0 || len(seq) > len(todo) {
		return false
	}
	for i := 0; i+len(seq) <= len(todo); i++ {
		igual := true
		for j := range seq {
			if todo[i+j] != seq[j] {
				igual = false
				break
			}
		}
		if igual {
			return true
		}
	}
	return false
}
