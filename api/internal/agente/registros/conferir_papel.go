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
	reNumero      = `(\d{1,3}(?:\.\d{3})+|\d+|(?:` + palavrasExtenso() + `)(?: e (?:` + palavrasExtenso() + `))*)`
	reAntesDoNum  = regexp.MustCompile(`\b(total(?: de| e| sao| foi| geral)?|ao todo|ha|sao|existem|temos|tem|somam|soma)\s*:?\s+` + reNumero + `\b`)
	reDepoisDoNum = regexp.MustCompile(`\b` + reNumero + `\s+(tarefas?|registros?|itens|item)\b`)
	reNoTotal     = regexp.MustCompile(`\b(no total|ao todo|no geral|total geral|totaliza)`)
	reFrase       = regexp.MustCompile(`[.!?;]+(?:\s|$)|\n`)
	reNomeResp    = `(\p{L}[\p{L}'-]*(?:[ \t]+[\p{L}'-]+){0,3})`
	reResponsavel = []*regexp.Regexp{
		regexp.MustCompile(`\bresponsave(?:l|is)(?:[ \t]+(?:e|sao|era|foi|sera|fica com|ficou com)[ \t]+|[ \t]*:[ \t]*)` + reNomeResp),
		regexp.MustCompile(`\batribuid[ao]s?[ \t]+(?:a|ao|para)[ \t]+` + reNomeResp),
		regexp.MustCompile(`\b(?:a cargo de|sob responsabilidade de|cuidad[ao]s? por|com)[ \t]+` + reNomeResp),
	}
	// naoNome são as palavras que, logo depois de "com" ou "responsável", não são nome; também encerram um nome.
	naoNome = strings.Fields(`o a os as um uma uns umas e de da do das dos que em no na nos nas para por pelo pela ao aos
		ate como mas ou sem cada todos todas todo toda varios varias mais menos ele ela eles elas voce isso este esta esse
		essa prazo prazos status lista listas espaco espacos pasta pastas responsavel responsaveis base total data datas
		fotografia assinatura filtro filtros tarefa tarefas registro registros item itens aviso avisos campo campos
		titulo valor valores nome nomes historico historica atual mes meses ano anos dia dias vencimento prioridade
		situacao id ids relacao seguinte seguintes nenhum nenhuma outro outra outros outras sha256 sucesso base`)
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
// "Ana Souza", "com Ana Lima" não. Depois de "com" ou "responsável", palavra comum (prazo, status, o, a) não é nome.
func responsaveisConferem(t string, c *colhido) bool {
	for _, re := range reResponsavel {
		for _, m := range re.FindAllStringSubmatch(t, -1) {
			nome := palavrasDoNome(m[1])
			if len(nome) > 0 && !slices.ContainsFunc(c.responsaveis, func(r string) bool { return casaNome(nome, strings.Fields(r)) }) {
				return false
			}
		}
	}
	return true
}

// palavrasDoNome tira o artigo do começo e corta o candidato na primeira palavra comum; se começa com palavra comum
// ou dígito, não é nome.
func palavrasDoNome(s string) []string {
	var nome []string
	ps := strings.Fields(s)
	for len(ps) > 1 && slices.Contains([]string{"o", "a", "os", "as"}, ps[0]) {
		ps = ps[1:]
	}
	for _, p := range ps {
		if slices.Contains(naoNome, p) || strings.IndexFunc(p, unicode.IsDigit) >= 0 {
			break
		}
		nome = append(nome, p)
	}
	return nome
}

// casaNome: um é prefixo, palavra a palavra, do outro.
func casaNome(nome, resp []string) bool {
	n := min(len(nome), len(resp))
	return n > 0 && slices.Equal(nome[:n], resp[:n])
}
