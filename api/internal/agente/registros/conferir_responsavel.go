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
	antes     bool // o nome vem antes do papel ("Carla Dias é a responsável"): vale o fim do candidato
}

var (
	// reNomeResp: um nome de até quatro palavras ou a enumeração "A, B e C" (todo item é conferido).
	reNomeResp     = `((?:` + rePalavrasResp + `(?:,[ \t]*` + rePalavrasResp + `)+[ \t]+e[ \t]+)?` + rePalavrasResp + `)`
	rePalavrasResp = `\p{L}[\p{L}'-]*(?:[ \t]+[\p{L}'-]+){0,3}`
	reResponsavel  = []gatilho{
		{regexp.MustCompile(`(?i)\b(?:responsave(?:l|is)|don[ao]s?|encarregad[ao]s?)(?:[ \t]+(?:pel[ao]s?|d[ao]s?)[ \t]+[\p{L}\p{N}_-]+)?` +
			`(?:[ \t]+(?:e|sao|era|foi|sera|fica com|ficou com)[ \t]+|[ \t]*:[ \t]*)` + reNomeResp), true, false},
		{regexp.MustCompile(`(?i)\b(?:tem|teve|tinha)[ \t]+como[ \t]+(?:responsave(?:l|is)|don[ao]s?|encarregad[ao]s?)[ \t]+` +
			reNomeResp), true, false},
		{regexp.MustCompile(`(?i)\b(?:atribuid|designad|delegad|repassad)[ao]s?[ \t]+(?:a|ao|aos|para)[ \t]+` + reNomeResp), true, false},
		{regexp.MustCompile(`(?i)\b(?:a cargo de|sob (?:a )?responsabilidade de|cuidad[ao]s? por|(?:sob|aos) (?:os )?cuidados? de)[ \t]+` +
			reNomeResp), true, false},
		{regexp.MustCompile(`(?i)\b(?:esta|estao|estava|estavam|fica|ficam|ficou|ficaram)[ \t]+com[ \t]+` + reNomeResp), true, false},
		// nome antes do papel, em qualquer ordem: "Carla Dias é a responsável", "quem cuida da c01 é joana prado"
		{regexp.MustCompile(`(?i)` + reNomeResp + `[ \t]+(?:e|sao|foi|era|sera)[ \t]+(?:(?:a|o|as|os)[ \t]+)?(?:responsave(?:l|is)|don[ao]s?|encarregad[ao]s?)\b`), true, true},
		{regexp.MustCompile(`(?i)\bquem[ \t]+(?:cuida|cuidou|acompanha|acompanhou|toca|conduz|responde|esta com|fica com|ficou com)` +
			`\b[^,:]*?\b(?:e|sao|foi|era)[ \t]+` + reNomeResp + `[ \t]*(?:[,)]|$)`), true, false},
		{regexp.MustCompile(`(?i)\bcom[ \t]+` + reNomeResp), false, false},
		// "a c01 é do marcos": posse, só antes de pontuação ou do fim, para "é da lista X com prazo" não virar nome.
		{regexp.MustCompile(`(?i)\be d[ao]s?[ \t]+` + reNomeResp + `[ \t]*(?:[,)]|$)`), true, false},
	}
	// reNegaPessoa: frase que nega ter achado a pessoa ("não achei nenhuma tarefa com a Carla Dias"); o nome que a
	// pessoa perguntou pode ser repetido nela sem ter vindo da ferramenta.
	reNegaPessoa = regexp.MustCompile(`(?i)\b(?:nenhum|nenhuma|nao (?:achei|encontrei|localizei|ha|existe|existem|aparece|aparecem))\b`)
	// reSujeitoQualquerCaixa: até quatro palavras no começo da frase (depois do marcador de lista e do negrito) e um
	// verbo que só pessoa faz ("carla dias também cuida de tarefas"): em qualquer caixa, o sujeito é pessoa e tem de
	// ser responsável devolvido. Fora "tem", "está", "fica", "trata": "o sistema tem", "o caso trata de".
	reSujeitoQualquerCaixa = regexp.MustCompile(`(?i)^[ \t*_>#-]*(?:\d{1,3}[.)][ \t*_]*)?(\p{L}+(?:[ \t]+\p{L}+){0,5}?)` +
		`[ \t]+(?:(?:tambem|ainda|agora|ja|so)[ \t]+)?(?:(?:esta|estava|vem|segue)[ \t]+(?:cuidando|acompanhando|conduzindo)|cuida|cuidam|cuidou|cuidara|assumiu|pegou|toca|tocou|acompanha|` +
		`acompanhou|conduz|conduziu|tem[ \t]+(?:(?:a|as|o|os)[ \t]+)?(?:\d+[ \t]+)?(?:tarefas?\b|\p{L}*\d[\p{L}\d]*))\b`)
	semAcentoCaixa = strings.NewReplacer("Á", "A", "À", "A", "Â", "A", "Ã", "A", "É", "E", "Ê", "E", "Í", "I", "Ó", "O",
		"Ô", "O", "Õ", "O", "Ú", "U", "Ü", "U", "Ç", "C")
)

// semAcentoComCaixa tira o acento e mantém a caixa, para o gatilho casar e a maiúscula do original continuar visível.
func semAcentoComCaixa(s string) string { return semAcento.Replace(semAcentoCaixa.Replace(s)) }

// responsaveisConferem confere cada nome posto como responsável (ver o tipo gatilho); texto é o original.
func responsaveisConferem(texto, pergunta string, c *colhido) bool {
	perg := normalizar(pergunta)
	for _, f := range frases(semAcentoComCaixa(texto)) {
		if !sujeitosConferem(f, perg, c) {
			return false
		}
		for _, g := range reResponsavel {
			for _, m := range g.re.FindAllStringSubmatchIndex(f, -1) {
				negada := negaNaOracao(f[:m[0]])
				explicito := g.explicito || reOracaoDePosse.MatchString(normalizar(oracaoEm(f, m[0], m[1])))
				cand := f[m[2]:m[3]]
				if g.antes {
					cand = strings.Join(nomeDoFim(strings.Fields(cand), c), " ")
				}
				for _, nome := range nomesDoCandidato(cand, c) {
					if !c.pessoaConfere(nome, explicito, negada, perg) {
						return false
					}
				}
			}
		}
	}
	return true
}

// sujeitosConferem: em cada oração (vírgula e dois-pontos separam: "Sim, ricardo cuida"), o sujeito de verbo que só
// pessoa faz é conferido em qualquer caixa, item a item na coordenação ("Ana Souza e beatriz cuidam"); só vale se
// todo item tem cara de nome ("não sei quem cuida" não). O nome da pergunta não vale: o sujeito afirma, não nega.
func sujeitosConferem(f, perg string, c *colhido) bool {
	for _, o := range strings.FieldsFunc(f, func(r rune) bool { return r == ',' || r == ':' }) {
		m := reSujeitoQualquerCaixa.FindStringSubmatch(o)
		if m == nil {
			continue
		}
		var nomes [][]string
		for _, parte := range partesDoCandidato(m[1]) {
			if nome := palavrasDoNome(parte, c); len(nome) != len(parte) {
				nomes = nil
				break
			}
			nomes = append(nomes, parte)
		}
		for _, nome := range nomes {
			if !c.pessoaConfere(nome, true, false, perg) {
				return false
			}
		}
	}
	return true
}

// negaNaOracao: a negação está na mesma oração do gatilho; vírgula e dois-pontos separam ("Não encontrei divergência,
// a c01 está com Carla Dias" não nega a Carla).
func negaNaOracao(antes string) bool {
	if i := strings.LastIndexAny(antes, ",:"); i >= 0 {
		antes = antes[i+1:]
	}
	return reNegaPessoa.MatchString(antes)
}

// pessoaConfere: nome (palavras com a caixa do texto) devolvido como responsável passa; com gatilho explícito, o resto
// reprova. Com gatilho fraco ("com", "é do"), o nome da pergunta que é objeto da própria negação passa ("não achei
// tarefa com a Carla Dias"); reprova o que tem cara de pessoa: com maiúscula (menos um texto devolvido inteiro, como o
// título "Tutela Antecipada") ou, em minúsculas, duas ou mais palavras que não são comuns nem saíram de texto
// devolvido ("com joão pereira", "é do marcos pereira").
func (c *colhido) pessoaConfere(nome []string, explicito, negada bool, pergunta string) bool {
	baixo := strings.Fields(normalizar(strings.Join(nome, " ")))
	if c.ehResponsavel(baixo) || negada && strings.Contains(pergunta, strings.Join(baixo, " ")) {
		return true
	}
	if explicito {
		return false
	}
	if unicode.IsUpper([]rune(nome[0])[0]) {
		return slices.Contains(c.textos, strings.Join(baixo, " "))
	}
	var proprias int
	for _, p := range baixo {
		if c.palavraDevolvida(p) {
			return true
		}
		if !slices.Contains(conectivos, p) {
			proprias++
		}
	}
	return proprias < 2
}

// nomeDoFim devolve as últimas palavras do candidato que podem ser nome ("não há divergência: Carla Dias" -> "Carla
// Dias"; "a tarefa de Carla Dias" -> "Carla Dias"), com conectivo no meio.
func nomeDoFim(ps []string, c *colhido) []string {
	baixo := strings.Fields(normalizar(strings.Join(ps, " ")))
	i := len(baixo)
	for i > 0 && (!c.corta(baixo[i-1:]) || i < len(baixo) && i > 1 && slices.Contains(conectivos, baixo[i-1]) && !c.corta(baixo[i-2:])) {
		i--
	}
	return ps[i:]
}

// conectivos podem ficar no meio de um nome ("Maria da Silva Lima", "joão da silva").
var conectivos = []string{"de", "da", "do", "dos", "das"}

// palavraDevolvida: a palavra está num texto ou rótulo devolvido (título, lista, status) e não é de um responsável
// ("silva" de "Maria da Silva Lima" não faz de "joão da silva" um título).
func (c *colhido) palavraDevolvida(p string) bool {
	tem := func(t string) bool { return slices.Contains(strings.Fields(t), p) }
	return (slices.ContainsFunc(c.textos, tem) || slices.ContainsFunc(c.rotulos, tem)) && !slices.ContainsFunc(c.responsaveis, tem)
}

// nomesDoCandidato separa o candidato nos itens da enumeração e devolve cada nome não vazio, com a caixa do texto.
func nomesDoCandidato(s string, c *colhido) [][]string {
	var nomes [][]string
	for _, parte := range partesDoCandidato(s) {
		if nome := palavrasDoNome(parte, c); len(nome) > 0 {
			nomes = append(nomes, nome)
		}
	}
	return nomes
}

// partesDoCandidato separa em vírgula e em "e"; o "com" que repete o gatilho na coordenação sai ("com ana e com
// jorge": jorge também é conferido).
func partesDoCandidato(s string) [][]string {
	var partes [][]string
	parte := []string{}
	for _, p := range append(strings.Fields(strings.ReplaceAll(s, ",", " e ")), "e") {
		if strings.ToLower(p) != "e" {
			parte = append(parte, p)
			continue
		}
		if len(partes) > 0 && len(parte) > 1 && strings.EqualFold(parte[0], "com") {
			parte = parte[1:]
		}
		if len(parte) > 0 {
			partes = append(partes, parte)
		}
		parte = []string{}
	}
	return partes
}

// palavrasDoNome tira o artigo do começo e corta o candidato na primeira palavra comum, termo do domínio ou do sistema
// (NM, ClickUp), verbo comum, dígito ou no começo de um rótulo devolvido inteiro ("com Trabalhista"); se começa com uma delas, não é
// nome. Palavra solta de um rótulo não corta: "com Marcos" é nome mesmo com a lista "Equipe Marcos". Conectivo (de,
// da, do) entre duas palavras de nome fica: "joão da silva".
func palavrasDoNome(ps []string, c *colhido) []string {
	baixo := strings.Fields(normalizar(strings.Join(ps, " ")))
	for len(baixo) > 1 && slices.Contains([]string{"o", "a", "os", "as"}, baixo[0]) {
		ps, baixo = ps[1:], baixo[1:]
	}
	var nome []string
	for i, p := range baixo {
		meio := i > 0 && i+1 < len(baixo) && slices.Contains(conectivos, p) && !c.corta(baixo[i+1:])
		if !meio && c.corta(baixo[i:]) {
			break
		}
		nome = append(nome, ps[i])
	}
	return nome
}

// corta: a primeira palavra encerra o nome (palavra comum, termo do domínio ou do sistema, verbo, dígito, rótulo).
func (c *colhido) corta(ps []string) bool {
	p := ps[0]
	return p == "com" || slices.Contains(naoNome, p) || slices.Contains(substantivosNaoPessoa, p) || slices.Contains(termosDoDominio, p) || slices.Contains(palavrasDoCaco, p) ||
		slices.Contains(verbosDeResponsavel, p) || slices.Contains(verbosComuns, p) || c.comecaRotulo(ps) ||
		strings.IndexFunc(p, unicode.IsDigit) >= 0
}

// ehResponsavel: o nome casa, palavra a palavra, com um responsável devolvido; título e lista não provam responsável.
func (c *colhido) ehResponsavel(nome []string) bool {
	return slices.ContainsFunc(c.responsaveis, func(r string) bool { return casaNome(nome, strings.Fields(r)) })
}
