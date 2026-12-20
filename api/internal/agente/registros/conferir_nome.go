package registros

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// Nome sem gatilho (etapa complementar da Fase 2, item 5): "Joana cuida disso", "quem está com isso é a Joana",
// "ficou com o Pedro". Todo nome próprio citado tem de estar no dicionário do que veio no resultado (responsáveis,
// espaços, listas, status, clientes, títulos) ou na pergunta; o resto é suspeito. Prefere recusar demais.
var (
	rePalavraMaiuscula = regexp.MustCompile(`\p{Lu}[\p{L}'-]*`)
	// verbosDeResponsavel: depois da primeira palavra da frase, fazem dela um provável nome ("Joana cuida disso").
	verbosDeResponsavel = strings.Fields(`cuida cuidou cuidara esta estava ficou fica assumiu pegou toca tocou acompanha
		acompanhou responde respondeu tem tinha conduz conduziu trata tratou`)
	// palavrasDoCaco são as palavras que o próprio CACO escreve com maiúscula no meio da frase.
	palavrasDoCaco = strings.Fields(`clickup clicknm nm caco brasilia whatsapp instagram meta google drive gmail inss`)
)

// nomesSoltosConferem: toda palavra com maiúscula fora do começo da frase, e a primeira da frase quando seguida de
// verbo de responsável, tem de estar no dicionário; sigla de até 3 letras (ID, OK) não conta. O nome que abre a
// frase como sujeito de um verbo de responsável tem de ser um responsável devolvido (sujeitoConfere).
func nomesSoltosConferem(texto, pergunta string, c *colhido) bool {
	dic := c.dicionario(pergunta)
	for _, idx := range rePalavraMaiuscula.FindAllStringIndex(texto, -1) {
		p := texto[idx[0]:idx[1]]
		if colado(texto[:idx[0]], false) || (len(p) <= 3 && strings.ToUpper(p) == p) {
			continue
		}
		if inicioDeFrase(texto[:idx[0]]) && !sujeitoConfere(texto[idx[0]:], c) {
			return false
		}
		n := normalizar(p)
		if dic[n] {
			continue
		}
		if !inicioDeFrase(texto[:idx[0]]) || seguidaDeVerbo(texto[idx[1]:]) {
			return false
		}
	}
	return true
}

func seguidaDeVerbo(depois string) bool {
	ps := strings.Fields(normalizar(depois))
	return len(ps) > 0 && slices.Contains(verbosDeResponsavel, strings.TrimFunc(ps[0], func(r rune) bool { return !unicode.IsLetter(r) }))
}

// dicionario são as palavras que podem vir com maiúscula: as de todo texto devolvido, as da pergunta, as palavras
// comuns (naoNome) e as do próprio CACO.
func (c *colhido) dicionario(pergunta string) map[string]bool {
	dic := map[string]bool{}
	for _, t := range append(append(slices.Clone(c.textos), c.responsaveis...), normalizar(pergunta)) {
		for _, p := range reToken.FindAllString(t, -1) {
			dic[p] = true
		}
	}
	for _, p := range append(slices.Clone(naoNome), palavrasDoCaco...) {
		dic[p] = true
	}
	return dic
}

// comecaRotulo diz se as palavras começam um espaço, pasta, lista, status, prioridade ou rótulo de grupo devolvido
// (ou são o começo dele): "com Trabalhista" fala da lista, não de um responsável.
func (c *colhido) comecaRotulo(ps []string) bool {
	return slices.ContainsFunc(c.rotulos, func(r string) bool { return casaNome(ps, strings.Fields(r)) })
}

// reSujeito: palavras com maiúscula seguidas no começo da frase e a palavra que vem depois.
var reSujeito = regexp.MustCompile(`^(\p{Lu}[\p{L}'-]*(?:[ \t]+\p{Lu}[\p{L}'-]*){0,3})[ \t]+(\p{L}+)`)

// sujeitoConfere: no começo da frase, nome seguido de verbo de responsável ("Joana Prado acompanha") só vale se casar
// com um responsável devolvido; estar no título ou na lista não basta. Palavra comum, do CACO ou rótulo inteiro passa.
func sujeitoConfere(frase string, c *colhido) bool {
	m := reSujeito.FindStringSubmatch(frase)
	if m == nil || !slices.Contains(verbosDeResponsavel, normalizar(m[2])) {
		return true
	}
	nome := strings.Fields(normalizar(m[1]))
	if slices.Contains(naoNome, nome[0]) || slices.Contains(palavrasDoCaco, nome[0]) ||
		slices.Contains(c.rotulos, strings.Join(nome, " ")) {
		return true
	}
	return c.ehResponsavel(nome)
}
