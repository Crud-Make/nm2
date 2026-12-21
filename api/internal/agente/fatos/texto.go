package fatos

import (
	"strconv"
	"strings"
	"unicode"
)

// Tetos de tamanho de um valor da origem dentro de um fato: um título longo não empurra o fato para fora da tela.
const (
	maxTitulo = 120
	maxValor  = 80
	maxID     = 40
)

// limpo tira de um valor da origem o que forjaria linha, campo ou fonte: controle (quebra de linha incluída) vira
// espaço, "·" vira hífen e colchetes viram parênteses, como o rodapé (registros/rastreio.go).
func limpo(s string, teto int) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(strings.NewReplacer("·", "-", "[", "(", "]", ")").Replace(s)), " ")
	if r := []rune(s); len(r) > teto {
		return string(r[:teto-1]) + "…"
	}
	return s
}

// citar põe um título entre aspas como dado: as aspas de dentro viram apóstrofo para o título não fechar a citação.
func citar(s string) string {
	s = strings.NewReplacer("“", "'", "”", "'", `"`, "'").Replace(limpo(s, maxTitulo))
	return "“" + s + "”"
}

// juntar escreve "a", "a e b", "a, b e c".
func juntar(vs []string) string {
	ls := make([]string, len(vs))
	for i, v := range vs {
		ls[i] = limpo(v, maxValor)
	}
	if len(ls) <= 1 {
		return strings.Join(ls, "")
	}
	return strings.Join(ls[:len(ls)-1], ", ") + " e " + ls[len(ls)-1]
}

// maiuscula sobe só a primeira letra.
func maiuscula(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

// termo é um nome do vocabulário com o gênero dele, para a concordância dos artigos e adjetivos.
type termo struct {
	Nome
	fem bool
}

func (t termo) forma(n int) string {
	if n == 1 {
		return t.Singular
	}
	return t.Plural
}

// quantos escreve "1 tarefa", "3 tarefas", "0 tarefas".
func (t termo) quantos(n int) string { return strconv.Itoa(n) + " " + t.forma(n) }

// g escolhe a forma masculina ou feminina.
func (t termo) g(masc, fem string) string {
	if t.fem {
		return fem
	}
	return masc
}

// o é o artigo; de, em, um, as contrações e o artigo plural.
func (t termo) o() string  { return t.g("o", "a") }
func (t termo) de() string { return t.g("do", "da") }
func (t termo) em() string { return t.g("no", "na") }
func (t termo) um() string { return t.g("um", "uma") }
func (t termo) os() string { return t.g("os", "as") }

// termoDe busca a chave num mapa do vocabulário; chave sem nome sai como veio, limpa, nos dois números.
func (v Vocabulario) termoDe(m map[string]Nome, chave string) termo {
	n, ok := m[chave]
	if !ok || n.Singular == "" {
		c := limpo(chave, maxValor)
		n = Nome{Singular: c, Plural: c}
	}
	if n.Plural == "" {
		n.Plural = n.Singular
	}
	return termo{Nome: n, fem: v.Feminino[chave] || v.Feminino[n.Singular]}
}

// entidade é o termo da entidade; sem nome no vocabulário, "registro".
func (v Vocabulario) entidade(chave string) termo {
	n := v.Entidade
	if n.Singular == "" {
		n = Nome{Singular: "registro", Plural: "registros"}
	}
	if n.Plural == "" {
		n.Plural = n.Singular
	}
	return termo{Nome: n, fem: v.Feminino[chave] || v.Feminino[n.Singular]}
}

// nomeVazio é o campo na frase fixa de campo vazio ("não tem prazo preenchido", como a do caminho antigo); o
// feminino vai como "o campo audiência", porque a frase fixa termina em "preenchido".
func nomeVazio(t termo) string { return t.g(t.Singular, "o campo "+t.Singular) }
