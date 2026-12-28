package registros

import (
	"regexp"
	"slices"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// semRastreio tira do texto do modelo a fotografia, a assinatura e o rodapé que ele escreveu: quem os escreve é o código.
func semRastreio(t string) string {
	t = reFontesModelo.ReplaceAllString(t, "")
	t = reLinhaRastreio.ReplaceAllString(t, "")
	t = reRastreio.ReplaceAllString(t, "")
	t = rePontoDobrado.ReplaceAllString(strings.ReplaceAll(t, " .", "."), "$1.$2")
	return strings.TrimSpace(reLinhasVazias.ReplaceAllString(t, "\n\n"))
}

var (
	reTrechoRastreio = regexp.MustCompile("(?im)(^[\\s>-]*|[.;]\\s+|\\s-\\s+)(\\**\\s*(?:fotografia|sha-?256|assinatura|hash)\\b" +
		"[^\\n]{0,40}?\\b[0-9a-f]{6,64}\\b(?:[\x60*\\s]*\\b[0-9a-f]{6,64}\\b)*[\x60*)\\]]*(?:\\s*\\([^)\\n]{0,20}\\))?)")
	reItemVazio = regexp.MustCompile(`\n[\s*-]*\n|\n[\s*-]*$`)
)

// semLinhasDeRastreio tira cada linha, item (" - ") ou frase que começa pelo rótulo fotografia, sha256, assinatura
// ou hash e traz hex, do rótulo até o hex; o hex que não foi devolvido vira falha, e o sha256 dito à equipe também.
// Nada disso troca a resposta: o rodapé do código é a única fonte. Hex no meio da frase continua conferido.
func semLinhasDeRastreio(texto string, papel sessao.Papel, c *colhido) (string, []string) {
	var falhas []string
	anotar := func(f string) {
		if !slices.Contains(falhas, f) {
			falhas = append(falhas, f)
		}
	}
	t := reTrechoRastreio.ReplaceAllStringFunc(texto, func(m string) string {
		g := reTrechoRastreio.FindStringSubmatch(m)
		for _, h := range reHex.FindAllString(g[2], -1) {
			switch {
			case !c.hashDevolvido(h):
				anotar(FalhaHashInventado)
			case papel != sessao.Admin && c.ehSha(h):
				anotar(FalhaFotografiaEquipe)
			}
		}
		if strings.TrimSpace(g[1]) == "-" {
			return "\n" // item no meio da linha: o que vem depois começa frase nova
		}
		return g[1]
	})
	return strings.TrimSpace(reItemVazio.ReplaceAllString(t, "\n")), falhas
}

// ehSha: o hex é prefixo do sha256 de uma fotografia devolvida (não de uma assinatura).
func (c *colhido) ehSha(h string) bool {
	h = strings.ToLower(h)
	return slices.ContainsFunc(c.shas, func(x string) bool { return strings.HasPrefix(x, h) })
}
