package contato

import (
	"errors"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Limites da busca, iguais aos do contrato; mínimo contado em letras e dígitos (nm-connect #1835: "a" trazia a base).
const (
	buscaMinima = 2
	buscaMaxima = 80
)

// ErrBuscaInvalida é o termo curto ou longo demais.
var ErrBuscaInvalida = errors.New("busca invalida")

// Termo é a busca pronta para o banco; o nome sem acento nem maiúscula é comparado no SQL (nome_normalizado).
type Termo struct {
	Nome    string   // escapado para o LIKE
	Digitos []string // os dígitos e, com 10 ou 11, também com o 55 na frente; nil quando o termo tem letra
}

// escaparLike tira o sentido de %, _ e \ no LIKE: a pessoa procura o texto, não um padrão.
var escaparLike = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// ligacoes não contam na busca pelo nome: "Maria da Silva" também é a "Maria Silva".
var ligacoes = []string{"de", "da", "do", "das", "dos", "e"}

// PalavrasDoNome são as que o nome tem de ter, em qualquer ordem, escapadas para o LIKE.
func PalavrasDoNome(busca string) []string {
	return slices.DeleteFunc(strings.Fields(escaparLike.Replace(busca)), func(p string) bool { return slices.Contains(ligacoes, strings.ToLower(p)) })
}

// NormalizarBusca valida o termo e separa o nome dos dígitos; é a regra única da lista e do buscar_contato.
func NormalizarBusca(texto string) (Termo, error) {
	texto = strings.TrimSpace(texto)
	var digitos strings.Builder
	uteis, letras := 0, false
	for _, r := range texto {
		switch {
		case r >= '0' && r <= '9':
			uteis++
			digitos.WriteRune(r)
		case unicode.IsLetter(r):
			uteis++
			letras = true
		}
	}
	if uteis < buscaMinima || utf8.RuneCountInString(texto) > buscaMaxima {
		return Termo{}, ErrBuscaInvalida
	}
	t := Termo{Nome: escaparLike.Replace(texto)}
	if !letras {
		d := digitos.String()
		t.Digitos = []string{d}
		if len(d) == 10 || len(d) == 11 {
			t.Digitos = append(t.Digitos, "55"+d)
		}
	}
	return t, nil
}
