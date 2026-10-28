package minutas

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// reEndereco é o logradouro escrito com o nome até o número ("Rua das Flores, nº 120").
var reEndereco = regexp.MustCompile(`(?:Rua|Av\.|Avenida|Travessa|Alameda|Praça|Rodovia|Estrada|Largo)\s+[^,;\n\d]{1,80}?,?\s*(?:n[º°o]?\.?\s*)?\d+`)

// reValor é o valor em reais ("R$ 1.234,56", "R$1500").
var reValor = regexp.MustCompile(`R\$\s?\d{1,3}(?:\.\d{3})*(?:,\d{2})?|R\$\s?\d+(?:,\d{2})?`)

// reNomeProprio é a sequência de 2+ palavras capitalizadas, com os conectivos do nome no meio.
var reNomeProprio = regexp.MustCompile(`\p{Lu}\p{L}+(?:\s+(?:(?:de|da|do|dos|das|e)\s+)?\p{Lu}\p{L}+)+`)

// novoAnonimizadorSigiloso também tarja os nomes de terceiros (minuta sigilosa e revisão de peça).
func novoAnonimizadorSigiloso(fichas ...string) *anonimizador {
	a := novoAnonimizador(fichas...)
	a.pessoas = true
	return a
}

func (a *anonimizador) trocarTodos(texto, tipo string, re *regexp.Regexp) string {
	return re.ReplaceAllStringFunc(texto, func(s string) string { return a.marcador(tipo, s) })
}

// trocarPessoas tarja o nome próprio cujo primeiro nome está na lista pt-BR (regra do nm-connect).
func (a *anonimizador) trocarPessoas(texto string) string {
	var b strings.Builder
	ultimo := 0
	for _, loc := range reNomeProprio.FindAllStringIndex(texto, -1) {
		achado := texto[loc[0]:loc[1]]
		antes, _ := utf8.DecodeLastRuneInString(texto[:loc[0]])
		primeiro, _, _ := strings.Cut(achado, " ")
		if loc[0] > 0 && unicode.IsLetter(antes) || !primeirosNomes[strings.ToLower(primeiro)] {
			continue
		}
		b.WriteString(texto[ultimo:loc[0]])
		b.WriteString(a.marcador("PESSOA", achado))
		ultimo = loc[1]
	}
	b.WriteString(texto[ultimo:])
	return b.String()
}
