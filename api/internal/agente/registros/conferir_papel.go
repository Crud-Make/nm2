package registros

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Conferência por papel (revisão da Fase 2, achados 1 a 5): número citado como contagem só vale se a ferramenta o
// devolveu como total ou contagem; nome citado como responsável só vale se veio como responsável.
var (
	reNumero      = `(\d{1,3}(?:\.\d{3})+|\d+|(?:` + palavrasExtenso() + `|mil)(?:(?: e | )(?:` + palavrasExtenso() + `|mil))*)`
	reAntesDoNum  = regexp.MustCompile(`\b(total(?: de| e| sao| foi| geral)?|ao todo|ha|sao|existem|temos|tem|somam|soma)\s*:?\s+` + reNumero + `\b`)
	reDepoisDoNum = regexp.MustCompile(`\b` + reNumero + `\s+(?:\p{L}+\s+)?(` + palavrasDeQuantidade + `)\b`)
	// palavrasDeQuantidade são os substantivos que fazem do número que vem antes uma contagem.
	palavrasDeQuantidade = `tarefas?|registros?|itens|item|casos?|clientes?|processos?|pendencias?|demandas?|atividades?`
	reNoTotal            = regexp.MustCompile(`\b(no total|ao todo|no geral|total geral|totaliza)`)
	reFrase              = regexp.MustCompile(`[.!?;]+(?:\s|$)|\n`)
	reNomeResp           = `(\p{L}[\p{L}'-]*(?:[ \t]+[\p{L}'-]+){0,3})`
	reResponsavel        = []*regexp.Regexp{
		regexp.MustCompile(`\bresponsave(?:l|is)(?:[ \t]+(?:pel[ao]s?|d[ao]s?)[ \t]+[\p{L}\p{N}_-]+)?` +
			`(?:[ \t]+(?:e|sao|era|foi|sera|fica com|ficou com)[ \t]+|[ \t]*:[ \t]*)` + reNomeResp),
		regexp.MustCompile(`\batribuid[ao]s?[ \t]+(?:a|ao|para)[ \t]+` + reNomeResp),
		regexp.MustCompile(`\b(?:a cargo de|sob responsabilidade de|cuidad[ao]s? por|com)[ \t]+` + reNomeResp),
		// "a c01 é do Marcos": só no fim da frase, para "é da lista X, com Ana" não virar nome.
		regexp.MustCompile(`\be d[ao]s?[ \t]+` + reNomeResp + `[ \t]*$`),
	}
	// naoNome são as palavras que, logo depois de "com" ou "responsável", não são nome; também encerram um nome.
	naoNome = strings.Fields(`o a os as um uma uns umas e de da do das dos que em no na nos nas para por pelo pela ao aos
		ate como mas ou sem cada todos todas todo toda varios varias mais menos ele ela eles elas voce isso este esta esse
		essa prazo prazos status lista listas espaco espacos pasta pastas responsavel responsaveis base total data datas
		fotografia assinatura filtro filtros tarefa tarefas registro registros item itens aviso avisos campo campos
		titulo valor valores nome nomes historico historica atual mes meses ano anos dia dias vencimento prioridade
		situacao id ids relacao seguinte seguintes nenhum nenhuma outro outra outros outras sha256 sucesso base
		numero numeros dado dados informacao informacoes certeza seguranca precisao exatidao consulta consultas`)
)

func ordenarPorTamanho(ps []string) {
	slices.SortFunc(ps, func(a, b string) int { return len(b) - len(a) })
}

// frases divide o texto normalizado nas frases e nas linhas.
func frases(t string) []string { return reFrase.Split(t, -1) }

// normalizarLinhas normaliza cada linha e mantém as quebras, para a frase e o item de lista não se juntarem.
func normalizarLinhas(s string) string {
	ls := strings.Split(s, "\n")
	for i, l := range ls {
		ls[i] = normalizar(l)
	}
	return strings.Join(ls, "\n")
}

// contagensConferem: em cada frase, o número de "há N", "são N", "total de N" ou "N tarefas" (em algarismo ou por
// extenso) tem de ser uma contagem devolvida; se a frase fala do total ("total", "no total", "ao todo"), tem de ser
// um total de consulta, não o de um grupo. O texto vem normalizado e sem os hashes, antes de tirar os textos
// devolvidos: número dentro de título não prova contagem.
func contagensConferem(t string, c *colhido) bool {
	for _, f := range frases(t) {
		doTotal := reNoTotal.MatchString(f)
		for _, m := range reAntesDoNum.FindAllStringSubmatch(f, -1) {
			if !contagemDevolvida(m[2], doTotal || strings.HasPrefix(m[1], "total"), c) {
				return false
			}
		}
		for _, m := range reDepoisDoNum.FindAllStringSubmatch(f, -1) {
			if !contagemDevolvida(m[1], doTotal, c) {
				return false
			}
		}
	}
	return true
}

func contagemDevolvida(s string, doTotal bool, c *colhido) bool {
	n, ok := deExtenso(s)
	if !ok {
		var err error
		if n, err = strconv.Atoi(strings.ReplaceAll(s, ".", "")); err != nil {
			return false
		}
	}
	if doTotal {
		return c.totais[n]
	}
	return c.contagens[n]
}

// responsaveisConferem: todo nome depois de "responsável é", "atribuída a", "com", "a cargo de" (uma ou mais
// palavras, qualquer caixa) tem de casar, palavra a palavra, com um responsável devolvido; "com Ana" vale para
// "Ana Souza", "com Ana Lima" não. Depois de "com" ou "responsável", palavra comum (prazo, status, o, a) ou de um
// espaço, lista ou status devolvido não é nome; "com Ana Souza e Joana" confere os dois nomes.
func responsaveisConferem(t string, c *colhido) bool {
	for _, f := range frases(t) {
		for _, re := range reResponsavel {
			for _, m := range re.FindAllStringSubmatch(f, -1) {
				for _, nome := range nomesDoCandidato(m[1], c) {
					if !c.ehResponsavel(nome) {
						return false
					}
				}
			}
		}
	}
	return true
}

// ehResponsavel: o nome casa, palavra a palavra, com um responsável devolvido; título e lista não provam responsável.
func (c *colhido) ehResponsavel(nome []string) bool {
	return slices.ContainsFunc(c.responsaveis, func(r string) bool { return casaNome(nome, strings.Fields(r)) })
}

// nomesDoCandidato separa o candidato em "e" e devolve cada nome não vazio.
func nomesDoCandidato(s string, c *colhido) [][]string {
	var nomes [][]string
	parte := []string{}
	for _, p := range append(strings.Fields(s), "e") {
		if p != "e" {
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

// palavrasDoNome tira o artigo do começo e corta o candidato na primeira palavra comum, verbo comum, dígito ou no
// começo de um rótulo devolvido inteiro ("com Trabalhista"); se começa com uma delas, não é nome. Palavra solta de um
// rótulo não corta: "com Marcos" é nome mesmo com a lista "Equipe Marcos".
func palavrasDoNome(ps []string, c *colhido) []string {
	var nome []string
	for len(ps) > 1 && slices.Contains([]string{"o", "a", "os", "as"}, ps[0]) {
		ps = ps[1:]
	}
	for i, p := range ps {
		if slices.Contains(naoNome, p) || slices.Contains(verbosDeResponsavel, p) || slices.Contains(verbosComuns, p) ||
			c.comecaRotulo(ps[i:]) || strings.IndexFunc(p, unicode.IsDigit) >= 0 {
			break
		}
		nome = append(nome, p)
	}
	return nome
}

// verbosComuns encerram o nome depois de "e" ("com Ana Souza e vence amanhã").
var verbosComuns = strings.Fields(`vence vencem venceu vencia sao foi sera era estao ficam aguarda aguardam precisa precisam
	deve devem segue seguem continua continuam`)

// casaNome: um é prefixo, palavra a palavra, do outro.
func casaNome(nome, resp []string) bool {
	n := min(len(nome), len(resp))
	return n > 0 && slices.Equal(nome[:n], resp[:n])
}
