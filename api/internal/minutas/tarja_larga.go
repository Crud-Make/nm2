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

// tarjarComPessoas é o tarjarGuardado com os nomes de terceiros ligados só neste texto. Liga e desliga o campo pessoas
// com defer: o anonimizador é de uma geração só e não pode ser usado por duas goroutines.
func (a *anonimizador) tarjarComPessoas(texto, origem string) (string, error) {
	antes := a.pessoas
	a.pessoas = true
	defer func() { a.pessoas = antes }()
	return a.tarjarGuardado(texto, origem)
}

func (a *anonimizador) trocarTodos(texto, tipo string, re *regexp.Regexp) string {
	return re.ReplaceAllStringFunc(texto, func(s string) string { return a.marcador(tipo, s) })
}

// rePalavra é cada palavra dentro do nome próprio achado.
var rePalavra = regexp.MustCompile(`\p{L}+`)

// trocarPessoas tarja o nome próprio a partir da primeira palavra que é primeiro nome da lista pt-BR (regra do
// nm-connect); o que vem antes dela ("Réu", "Requerente") fica.
func (a *anonimizador) trocarPessoas(texto string) string {
	var b strings.Builder
	ultimo := 0
	for _, loc := range reNomeProprio.FindAllStringIndex(texto, -1) {
		antes, _ := utf8.DecodeLastRuneInString(texto[:loc[0]])
		inicio := inicioDoNome(texto[loc[0]:loc[1]])
		if loc[0] > 0 && unicode.IsLetter(antes) || inicio < 0 {
			continue
		}
		b.WriteString(texto[ultimo : loc[0]+inicio])
		b.WriteString(a.marcador("PESSOA", texto[loc[0]+inicio:loc[1]]))
		ultimo = loc[1]
	}
	b.WriteString(texto[ultimo:])
	return b.String()
}

// inicioDoNome é a posição da primeira palavra da lista que tem outra palavra depois (nome tem 2+ palavras); -1 se não há.
func inicioDoNome(achado string) int {
	palavras := rePalavra.FindAllStringIndex(achado, -1)
	for i, p := range palavras[:len(palavras)-1] {
		if !primeirosNomes[strings.ToLower(achado[p[0]:p[1]])] {
			continue
		}
		if i > 0 && naoPessoa[strings.ToLower(achado[palavras[i-1][0]:palavras[i-1][1]])] {
			return -1 // "São Paulo", "Lei Maria da Penha": o nome é parte de lugar ou de lei
		}
		return p[0]
	}
	return -1
}

// naoPessoa são as palavras que, logo antes de um primeiro nome, fazem dele lugar ou lei.
var naoPessoa = map[string]bool{"são": true, "santa": true, "santo": true, "lei": true, "rua": true, "avenida": true, "praça": true}
