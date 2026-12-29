package controladoria

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/text/unicode/norm"
)

// minPalavrasDoNome é quantas palavras do nome identificam o cliente: só "Maria", ou "Clara" numa frase, serve a muita gente.
const minPalavrasDoNome = 2

var (
	// palavraOuSinal parte o texto em palavras e sinais: a pontuação encerra o nome.
	palavraOuSinal = regexp.MustCompile(`[\p{L}\p{M}\p{N}]+|[^\s\p{L}\p{M}\p{N}]`)
	particula      = map[string]bool{"de": true, "da": true, "do": true, "das": true, "dos": true, "e": true}
)

type clienteNomeado struct {
	id       pgtype.UUID
	palavras []string
}

// ClientesCitados devolve, para cada nome citado no texto, os clientes ativos do escritório a que ele serve; mais de um =
// o nome não identifica ninguém. O nome citado começa pela primeira palavra do nome do cliente, em ordem, sem ligar para
// acento e maiúscula; o do meio pode faltar.
func ClientesCitados(ctx context.Context, b Banco, tenant pgtype.UUID, texto string) ([][]pgtype.UUID, error) {
	ditas := palavraOuSinal.FindAllString(texto, -1)
	if len(ditas) < minPalavrasDoNome {
		return nil, nil
	}
	rows, err := b.Query(ctx, `SELECT id, nome FROM clientes WHERE tenant_id = $1 AND arquivado_em IS NULL
		AND split_part(`+fmt.Sprintf(nomeNormalizado, "nome")+`, ' ', 1) = ANY($2)`, tenant, simples(ditas))
	if err != nil {
		return nil, fmt.Errorf("clientes citados: %w", err)
	}
	clientes, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (clienteNomeado, error) {
		var c clienteNomeado
		var nome string
		err := r.Scan(&c.id, &nome)
		c.palavras = simples(palavraOuSinal.FindAllString(nome, -1))
		return c, err
	})
	if err != nil {
		return nil, fmt.Errorf("clientes citados: %w", err)
	}
	return citados(ditas, clientes), nil
}

// citados procura os nomes no texto; no mesmo ponto vale o nome que casa mais palavras.
func citados(ditas []string, clientes []clienteNomeado) [][]pgtype.UUID {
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
