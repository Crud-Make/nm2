// Package busca é a busca global da barra do topo (spec 056): texto em tudo do escritório e a pesquisa com IA.
package busca

import (
	"context"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Limites do NM ONE (useGlobalSearch.ts:122 e ia-busca/index.ts:42-43).
const (
	porTipoTexto = 4
	porTipoIA    = 10
	maxTermos    = 8
	minQuery     = 2
	maxQuery     = 600
	maxTrecho    = 220
)

// Resultado é uma linha achada; RefID aponta o contato dono (processo e mensagem) para a tela abrir a conversa.
type Resultado struct {
	Tipo          string  `json:"tipo"`
	ID            string  `json:"id"`
	Titulo        string  `json:"titulo"`
	Trecho        string  `json:"trecho"`
	RefID         *string `json:"refId"`
	Quando        *string `json:"quando"`
	Numero        *int    `json:"numero,omitempty"`
	PorQueImporta *string `json:"porQueImporta,omitempty"`
}

// Busca procura sempre dentro do tenant da sessão.
type Busca struct {
	Pool *pgxpool.Pool
}

// palavrasVazias são as do NM ONE (useGlobalSearch.ts:75-79).
var palavrasVazias = map[string]bool{
	"de": true, "da": true, "do": true, "das": true, "dos": true, "e": true, "a": true, "o": true, "as": true,
	"os": true, "em": true, "no": true, "na": true, "nos": true, "nas": true, "um": true, "uma": true,
	"para": true, "pra": true, "por": true, "com": true, "que": true, "se": true, "ao": true, "à": true,
	"é": true, "foi": true, "sobre": true,
}

// termosDaBusca segue useGlobalSearch.ts:81-87: a frase inteira primeiro, depois cada palavra útil.
func termosDaBusca(q string) []string {
	limpo := strings.Join(strings.Fields(q), " ")
	var palavras []string
	for _, p := range strings.Fields(limpo) {
		if len([]rune(p)) >= 2 && !palavrasVazias[strings.ToLower(p)] {
			palavras = append(palavras, p)
		}
	}
	if len(palavras) > 1 {
		palavras = append([]string{limpo}, palavras...)
	}
	return limitar(palavras)
}

// limitar corta em maxTermos e junta os dígitos do termo (o CNJ é gravado só com números).
func limitar(termos []string) []string {
	for _, t := range termos {
		d := strings.Map(func(r rune) rune {
			if unicode.IsDigit(r) {
				return r
			}
			return -1
		}, t)
		if len(d) >= 4 && d != t {
			termos = append(termos, d)
		}
	}
	if len(termos) > maxTermos {
		termos = termos[:maxTermos]
	}
	return termos
}

// Texto é a busca comum, enquanto a pessoa digita.
func (b *Busca) Texto(ctx context.Context, quem sessao.Identidade, q string) ([]Resultado, error) {
	termos := termosDaBusca(q)
	if len(termos) == 0 {
		return []Resultado{}, nil
	}
	return b.procurar(ctx, quem, termos, porTipoTexto)
}

// recortar devolve até maxTrecho caracteres em volta do primeiro termo achado.
func recortar(texto string, termos []string) string {
	r := []rune(strings.Join(strings.Fields(texto), " "))
	if len(r) <= maxTrecho {
		return string(r)
	}
	baixo := []rune(strings.ToLower(string(r)))
	inicio := 0
	for _, t := range termos {
		if i := strings.Index(string(baixo), strings.ToLower(t)); i >= 0 {
			inicio = max(0, len([]rune(string(baixo)[:i]))-maxTrecho/3)
			break
		}
	}
	fim := min(len(r), inicio+maxTrecho)
	return strings.TrimSpace(string(r[inicio:fim])) + "…"
}
