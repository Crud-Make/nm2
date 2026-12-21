package registros

import (
	"regexp"
	"slices"
	"strings"
)

// Ausência que falha fechada (segunda auditoria do P0, Spec 094, 20/12/2026): as regras daqui só barram. Na dúvida, a
// frase de ausência cai e a resposta vira a montada, que o código escreve.

// reNaoExisteValor: a ausência de um valor de dimensão, qualquer que seja o verbo ("não há a lista X", "não existe
// exatamente a lista X", "não aparece o status X"); não depende de "tarefa" ou "registro" por perto.
var reNaoExisteValor = regexp.MustCompile(`\b(?:nao|nem)\s+(?:ha|havia|existe|existem|existia|tem|consta|constam|` +
	`aparece|aparecem|apareceu|encontrei|localizei|achei|encontramos|localizamos|(?:foi|foram)\s+(?:encontrad|localizad|achad)\w*)` +
	`(?:\s+(?:o|a|os|as|um|uma|nenhum|nenhuma|qualquer|exatamente|mais))*\s+(?:espaco|pasta|lista|status|prioridade|responsav)`)

// palavrasVazias: palavra de domínio que aparece em valor devolvido e em qualquer frase sobre ele, sem apontar para o
// valor ("a lista", "outros status", "em andamento" pelo "em"); não conta para a ambiguidade.
var palavrasVazias = []string{"em", "de", "do", "da", "dos", "das", "e", "a", "o", "para", "com", "sem", "nos", "nas",
	"lista", "listas", "status", "espaco", "espacos", "pasta", "pastas", "prioridade", "prioridades", "responsavel",
	"responsaveis", "prazo", "prazos", "tarefa", "tarefas", "nao"}

// ehAusencia: a frase (normalizada) afirma ausência por algum dos detectores.
func ehAusencia(f string) bool {
	return reCampoAusente.MatchString(f) || reNaoAchado.MatchString(f) || reZero.MatchString(f) || reNaoExisteValor.MatchString(f)
}

// valoresDaConversa: todo valor de dimensão que alguma leitura trouxe (itens, grupos pela dimensão, valores_dos_filtros
// e responsáveis); rótulo de mês e de situação não é valor de dimensão.
func valoresDaConversa(c *colhido) []string {
	vs := slices.Concat(c.valoresDim, c.responsaveis)
	for _, v := range c.valores {
		for _, ns := range v.norms {
			vs = append(vs, ns...)
		}
	}
	return slices.DeleteFunc(slices.Compact(slices.Sorted(slices.Values(vs))), func(v string) bool { return len([]rune(v)) < 3 })
}

// ausenciaFechada: a frase de ausência não nega um valor devolvido (item 1), não cita parte de um valor devolvido sem
// ele inteiro (ambígua, item 2), e o "exatamente" só desfaz a ambiguidade colado no nome, com um valor parecido dito
// no texto e a base lida (item 5). todo é o texto inteiro, normalizado.
func ausenciaFechada(f, todo string, c *colhido) bool {
	vs := valoresDaConversa(c)
	if negaValor(f) && valorDitoAusente(f, vs) {
		return false
	}
	ps := parecidos(f, vs)
	if len(ps) == 0 {
		return true
	}
	return exatamenteDesfaz(f, todo, ps) && basesDoExatamente(f, c)
}

// negaValor: a frase nega o próprio valor ("não há a lista X", "não encontrei o status X"), não a contagem de tarefas
// dele ("nenhuma tarefa da lista X", conferida pelo recorte) nem a lacuna de um campo ("a lista X tem tarefa sem prazo").
func negaValor(f string) bool {
	return (reNaoExisteValor.MatchString(f) || reNaoAchado.MatchString(f)) && !reZero.MatchString(f)
}

// valorDitoAusente: o nome citado depois de uma palavra de dimensão é um valor devolvido ou o contém inteiro.
func valorDitoAusente(f string, vs []string) bool {
	for _, re := range reNomesCitados {
		for _, m := range re.FindAllStringSubmatch(f, -1) {
			n := strings.TrimSpace(m[1])
			if slices.ContainsFunc(vs, func(v string) bool { return semPalavra(n, v) != n }) {
				return true
			}
		}
	}
	return false
}

// parecidos: os valores devolvidos que não estão inteiros na frase mas têm uma palavra (3 letras ou mais, fora das
// vazias) dita nela.
func parecidos(f string, vs []string) []string {
	var ps []string
	for _, v := range vs {
		if semPalavra(f, v) != f {
			continue
		}
		if slices.ContainsFunc(strings.Fields(v), func(w string) bool {
			return len([]rune(w)) >= 3 && !slices.Contains(palavrasVazias, w) && semPalavra(f, w) != f
		}) {
			ps = append(ps, v)
		}
	}
	return ps
}

var reExatamenteNome = regexp.MustCompile(`\bexatamente\s+[*"'“]*([a-z0-9]+)`)

// exatamenteDesfaz: "exatamente" vem logo antes de uma palavra de um valor parecido ("chamada exatamente \"X\"",
// "exatamente X") e o texto lista inteiro ao menos um dos parecidos.
func exatamenteDesfaz(f, todo string, ps []string) bool {
	colado := slices.ContainsFunc(reExatamenteNome.FindAllStringSubmatch(f, -1), func(m []string) bool {
		return slices.ContainsFunc(ps, func(p string) bool { return slices.Contains(strings.Fields(p), m[1]) })
	})
	return colado && slices.ContainsFunc(ps, func(p string) bool { return semPalavra(todo, p) != todo })
}

// basesCobrem: a leitura de valores cobre a base da frase: a base citada foi lida com valores na dimensão dita, ou (a
// frase cita as duas ou nenhuma) foram lidas todas as bases que a identidade pode consultar.
func basesCobrem(f string, c *colhido) bool {
	if len(c.valores) == 0 {
		return false
	}
	ds := dimensoesCitadas(f)
	if b := baseCitada(f); b != "" && !citaAsDuasBases(f) {
		return slices.ContainsFunc(c.valores, func(v valoresLidos) bool {
			return v.base == b && slices.ContainsFunc(ds, func(d string) bool { return len(v.dims[d]) > 0 })
		})
	}
	return c.leuTodasAsBases()
}

// basesDoExatamente: a base do "exatamente" que desfaz a ambiguidade. A base citada (ou as duas) tem de ter sido lida;
// sem base citada basta a leitura que trouxe os parecidos. Exigir as duas bases também aqui derruba o caso real 45#24
// (admin, só a histórica lida), que TestR3_SemFalhaDeAusenciaIndevida manda manter.
func basesDoExatamente(f string, c *colhido) bool {
	if baseCitada(f) == "" {
		return len(c.valores) > 0
	}
	return basesCobrem(f, c)
}

// grupo guarda o rótulo de um grupo devolvido (colher.go): o agrupado por responsável é pessoa; o agrupado por espaço,
// pasta, lista, status ou prioridade é também valor de dimensão; o de mês e de situação é só rótulo.
func (c *colhido) grupo(agrupado, rotulo string) {
	switch n := normalizar(rotulo); {
	case agrupado == "responsavel":
		c.responsaveis = append(c.responsaveis, n)
	case slices.Contains(chavesDeRotulo, agrupado):
		c.rotulos, c.valoresDim = append(c.rotulos, n), append(c.valoresDim, n)
	default:
		c.rotulos = append(c.rotulos, n)
	}
}
