// Package citado acha, num texto livre, os nomes de cliente ditos nele: o nome inteiro e o primeiro nome sozinho.
package citado

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/text/unicode/norm"
)

const minPalavrasDoNome = 2 // quantas palavras do nome identificam o cliente sem outra prova; uma só passa pelas travas de Curtos

var (
	// palavraOuSinal parte o texto em palavras e sinais: a pontuação encerra o nome.
	palavraOuSinal = regexp.MustCompile(`[\p{L}\p{M}\p{N}]+|[^\s\p{L}\p{M}\p{N}]`)
	particula      = palavras("de da do das dos e")
)

// Cliente é o nome do cadastro partido em palavras.
type Cliente struct {
	id              pgtype.UUID
	palavras        []string
	semPrimeiroNome bool // empresa, ou cadastro como "Cliente Exemplo": "o cliente ligou" não é ele
}

// NovoCliente parte o nome do cadastro; cnpj diz que é empresa.
func NovoCliente(id pgtype.UUID, nome string, cnpj bool) Cliente {
	ps := Palavras(nome)
	return Cliente{id: id, palavras: ps, semPrimeiroNome: cnpj || slices.ContainsFunc(ps, func(p string) bool { return palavraDeEmpresa[p] }) ||
		len(ps) > 0 && (tratamento[ps[0]] || cargoOuLugar[ps[0]])}
}

// Palavras parte o texto em palavras e sinais, em minúscula e sem acento.
func Palavras(texto string) []string {
	return simples(palavraOuSinal.FindAllString(texto, -1))
}

// Inteiros devolve, para cada nome dito com duas palavras ou mais, os clientes a que ele serve. O nome começa pela primeira
// palavra do nome do cliente, em ordem; o do meio pode faltar. No mesmo ponto vale o nome que casa mais palavras.
func Inteiros(dito string, clientes []Cliente) [][]pgtype.UUID {
	ditas := palavraOuSinal.FindAllString(dito, -1)
	texto := simples(ditas)
	var out [][]pgtype.UUID
	for i := 0; i < len(texto); i++ {
		melhor, fim, ids := minPalavrasDoNome, i, []pgtype.UUID(nil)
		for _, c := range clientes {
			n, ate := casar(ditas[i:], texto[i:], c.palavras)
			if n > melhor {
				melhor, ids = n, nil
			}
			if n == melhor {
				ids, fim = append(ids, c.id), i+ate-1
			}
		}
		if len(ids) > 0 {
			out, i = append(out, ids), fim
		}
	}
	return out
}

// casar conta as palavras do nome ditas em seguida no começo do texto e onde elas acabam; 0 quando quem foi citado tem
// outro sobrenome ("Maria Souza Prado" não é a cliente Maria Souza).
func casar(ditas, texto, nome []string) (n, ate int) {
	resto := nome
	for i, p := range texto {
		j := slices.Index(resto, p)
		switch {
		case i == 0 && j != 0:
			return 0, 0
		case j >= 0:
			resto = resto[j+1:]
			if !particula[p] {
				n, ate = n+1, i+1
			}
		case particula[p] && p != "e":
		default:
			if r, _ := utf8.DecodeRuneInString(ditas[i]); unicode.IsUpper(r) {
				return 0, 0
			}
			return n, ate
		}
	}
	return n, ate
}

// simples deixa cada palavra minúscula e sem acento.
func simples(ps []string) []string {
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = strings.Map(func(r rune) rune {
			if unicode.Is(unicode.Mn, r) {
				return -1
			}
			return r
		}, norm.NFD.String(strings.ToLower(p)))
	}
	return out
}
