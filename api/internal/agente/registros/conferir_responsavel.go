package registros

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// Responsável por contexto (rodada 2, achado "com o NM"): o gatilho diz se o texto põe alguém como responsável, e o
// candidato só é pessoa se casar com um responsável devolvido neste pedido (qualquer caixa, nome composto) ou, nos
// gatilhos fracos ("com", "é do" no fim), se vier com maiúscula no texto e não for termo do sistema nem rótulo
// devolvido. Palavra comum minúscula depois de "com" ("o tempo", "texto", "o sistema") não é pessoa. Depois de
// gatilho explícito ("responsável:", "atribuída a", "a cargo de", "está com"), todo nome que não casa reprova.
type gatilho struct {
	re        *regexp.Regexp
	explicito bool
}

var (
	reNomeResp    = `(\p{L}[\p{L}'-]*(?:[ \t]+[\p{L}'-]+){0,3})`
	reResponsavel = []gatilho{
		{regexp.MustCompile(`(?i)\bresponsave(?:l|is)(?:[ \t]+(?:pel[ao]s?|d[ao]s?)[ \t]+[\p{L}\p{N}_-]+)?` +
			`(?:[ \t]+(?:e|sao|era|foi|sera|fica com|ficou com)[ \t]+|[ \t]*:[ \t]*)` + reNomeResp), true},
		{regexp.MustCompile(`(?i)\batribuid[ao]s?[ \t]+(?:a|ao|para)[ \t]+` + reNomeResp), true},
		{regexp.MustCompile(`(?i)\b(?:a cargo de|sob responsabilidade de|cuidad[ao]s? por)[ \t]+` + reNomeResp), true},
		{regexp.MustCompile(`(?i)\b(?:esta|estao|estava|estavam|fica|ficam|ficou|ficaram)[ \t]+com[ \t]+` + reNomeResp), true},
		{regexp.MustCompile(`(?i)\bcom[ \t]+` + reNomeResp), false},
		// "a c01 é do Marcos": só no fim da frase, para "é da lista X, com Ana" não virar nome.
		{regexp.MustCompile(`(?i)\be d[ao]s?[ \t]+` + reNomeResp + `[ \t]*$`), false},
	}
	// reNegaPessoa: frase que nega ter achado a pessoa ("não achei nenhuma tarefa com a Carla Dias"); o nome que a
	// pessoa perguntou pode ser repetido nela sem ter vindo da ferramenta.
	reNegaPessoa = regexp.MustCompile(`(?i)\b(?:nenhum|nenhuma|nao (?:achei|encontrei|localizei|ha|existe|existem|aparece|aparecem))\b`)
	// reSujeitoQualquerCaixa: até quatro palavras no começo da frase (depois do marcador de lista e do negrito) e um
	// verbo que só pessoa faz ("carla dias também cuida de tarefas"): em qualquer caixa, o sujeito é pessoa e tem de
	// ser responsável devolvido. Fora "tem", "está", "fica", "trata": "o sistema tem", "o caso trata de".
	reSujeitoQualquerCaixa = regexp.MustCompile(`(?i)^[ \t*_>#-]*(?:\d{1,3}[.)][ \t*_]*)?(\p{L}+(?:[ \t]+\p{L}+){0,3}?)` +
		`[ \t]+(?:(?:tambem|ainda|agora|ja|so)[ \t]+)?(?:cuida|cuidam|cuidou|cuidara|assumiu|pegou|toca|tocou|acompanha|` +
		`acompanhou|conduz|conduziu)\b`)
	semAcentoCaixa = strings.NewReplacer("Á", "A", "À", "A", "Â", "A", "Ã", "A", "É", "E", "Ê", "E", "Í", "I", "Ó", "O",
		"Ô", "O", "Õ", "O", "Ú", "U", "Ü", "U", "Ç", "C")
)

// semAcentoComCaixa tira o acento e mantém a caixa, para o gatilho casar e a maiúscula do original continuar visível.
func semAcentoComCaixa(s string) string { return semAcento.Replace(semAcentoCaixa.Replace(s)) }

// responsaveisConferem confere cada nome posto como responsável (ver o tipo gatilho); texto é o original.
func responsaveisConferem(texto, pergunta string, c *colhido) bool {
	perg := normalizar(pergunta)
	for _, f := range frases(semAcentoComCaixa(texto)) {
		negada := reNegaPessoa.MatchString(f)
		if m := reSujeitoQualquerCaixa.FindStringSubmatch(f); m != nil {
			sujeito := strings.Fields(m[1]) // só se o sujeito inteiro tem cara de nome ("não sei quem cuida" não)
			if nome := palavrasDoNome(sujeito, c); len(nome) == len(sujeito) && !c.pessoaConfere(nome, true, negada, perg) {
				return false
			}
		}
		for _, g := range reResponsavel {
			for _, m := range g.re.FindAllStringSubmatch(f, -1) {
				for _, nome := range nomesDoCandidato(m[1], c) {
					if !c.pessoaConfere(nome, g.explicito, negada, perg) {
						return false
					}
				}
			}
		}
	}
	return true
}

// pessoaConfere: nome (palavras com a caixa do texto) devolvido como responsável passa; repetido da pergunta em
// frase que nega a pessoa passa; com gatilho explícito, o resto reprova; com gatilho fraco, só reprova com maiúscula.
func (c *colhido) pessoaConfere(nome []string, explicito, negada bool, pergunta string) bool {
	baixo := strings.Fields(normalizar(strings.Join(nome, " ")))
	if c.ehResponsavel(baixo) || (negada && strings.Contains(pergunta, strings.Join(baixo, " "))) {
		return true
	}
	return !explicito && !unicode.IsUpper([]rune(nome[0])[0])
}

// nomesDoCandidato separa o candidato em "e" e devolve cada nome não vazio, com a caixa do texto.
func nomesDoCandidato(s string, c *colhido) [][]string {
	var nomes [][]string
	parte := []string{}
	for _, p := range append(strings.Fields(s), "e") {
		if strings.ToLower(p) != "e" {
			parte = append(parte, p)
			continue
		}
		if nome := palavrasDoNome(parte, c); len(nome) > 0 {
			nomes = append(nomes, nome)
		}
		parte = []string{}
	}
	return nomes
}

// palavrasDoNome tira o artigo do começo e corta o candidato na primeira palavra comum, termo do sistema (NM, ClickUp),
// verbo comum, dígito ou no começo de um rótulo devolvido inteiro ("com Trabalhista"); se começa com uma delas, não é
// nome. Palavra solta de um rótulo não corta: "com Marcos" é nome mesmo com a lista "Equipe Marcos".
func palavrasDoNome(ps []string, c *colhido) []string {
	baixo := strings.Fields(normalizar(strings.Join(ps, " ")))
	for len(baixo) > 1 && slices.Contains([]string{"o", "a", "os", "as"}, baixo[0]) {
		ps, baixo = ps[1:], baixo[1:]
	}
	var nome []string
	for i, p := range baixo {
		if slices.Contains(naoNome, p) || slices.Contains(palavrasDoCaco, p) || slices.Contains(verbosDeResponsavel, p) ||
			slices.Contains(verbosComuns, p) || c.comecaRotulo(baixo[i:]) || strings.IndexFunc(p, unicode.IsDigit) >= 0 {
			break
		}
		nome = append(nome, ps[i])
	}
	return nome
}

// ehResponsavel: o nome casa, palavra a palavra, com um responsável devolvido; título e lista não provam responsável.
func (c *colhido) ehResponsavel(nome []string) bool {
	return slices.ContainsFunc(c.responsaveis, func(r string) bool { return casaNome(nome, strings.Fields(r)) })
}
