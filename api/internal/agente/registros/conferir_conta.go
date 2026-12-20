package registros

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Conta derivada e aproximação (etapa complementar da Fase 2, item 5): a consulta é exata, então porcentagem, soma e
// diferença só passam se o resultado sair dos números de contagem devolvidos, e palavra de aproximação junto de
// número ("umas 30", "cerca de 30") é sempre recusada, porque leva a pessoa a ler estimativa onde há contagem exata.
var (
	rePorcentagem = regexp.MustCompile(`\b(\d{1,3}(?:[.,]\d+)?)\s*(?:%|por cento)`)
	reSoma        = regexp.MustCompile(`\b(?:somando|somados|somadas|somam|soma|somar|juntos|juntas|juntando)\b(?:\s+\p{L}+){0,3}?\s+` + reNumero + `\b`)
	reDiferenca   = regexp.MustCompile(`\b` + reNumero + `(?:\s+\p{L}+)?\s+(?:a mais|a menos|de diferenca)\b|\bdiferenca de\s+` + reNumero + `\b`)
	reAproximacao = regexp.MustCompile(`\b(?:umas|uns|cerca de|aproximadamente|mais ou menos|quase|por volta de|em torno de|` +
		`perto de|ao redor de|mais de|menos de|pelo menos|no minimo|no maximo|acima de|abaixo de|aprox\.?)\s+` + reNumero + `\b`)
)

// contasConferem tira do texto (normalizado, sem hashes) a porcentagem, a soma e a diferença que batem com as
// contagens devolvidas; devolve falso se alguma não bate ou se há aproximação junto de número diferente de um.
func contasConferem(t string, c *colhido) (string, bool) {
	ok := true
	for _, m := range reAproximacao.FindAllStringSubmatch(t, -1) {
		if n, lido := lerNumero(m[1]); !lido || n != 1 {
			ok = false
		}
	}
	t = rePorcentagem.ReplaceAllStringFunc(t, func(s string) string {
		if !porcentagemDevolvida(rePorcentagem.FindStringSubmatch(s)[1], c) {
			ok = false
		}
		return " "
	})
	trocar := func(re *regexp.Regexp, vale func(int) bool) {
		t = re.ReplaceAllStringFunc(t, func(s string) string {
			m := re.FindStringSubmatch(s)
			n, lido := lerNumero(strings.Join(m[1:], "")) // em reDiferenca, só um dos dois grupos casa
			if !lido || !vale(n) {
				ok = false
			}
			return " "
		})
	}
	trocar(reSoma, func(n int) bool { return c.contagens[n] || c.combina(n, func(a, b int) int { return a + b }) })
	trocar(reDiferenca, func(n int) bool { return c.combina(n, func(a, b int) int { return a - b }) })
	return t, ok
}

// lerNumero lê algarismo (com ponto de milhar) ou número por extenso.
func lerNumero(s string) (int, bool) {
	if n, ok := deExtenso(s); ok {
		return n, true
	}
	n, err := strconv.Atoi(strings.ReplaceAll(s, ".", ""))
	return n, err == nil
}

// combina diz se n é op(a, b) para duas contagens devolvidas, com a diferente de b.
func (c *colhido) combina(n int, op func(a, b int) int) bool {
	for a := range c.contagens {
		for b := range c.contagens {
			if a != b && op(a, b) == n {
				return true
			}
		}
	}
	return false
}

// porcentagemDevolvida: p é grupo/total*100 para uma contagem e um total devolvidos, arredondada a inteiro ou a uma casa.
func porcentagemDevolvida(s string, c *colhido) bool {
	p, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
	if err != nil {
		return false
	}
	for g := range c.contagens {
		for t := range c.totais {
			if t == 0 || g > t {
				continue
			}
			v := 100 * float64(g) / float64(t)
			if p == math.Round(v) || p == math.Round(v*10)/10 {
				return true
			}
		}
	}
	return false
}
