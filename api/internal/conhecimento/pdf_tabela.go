package conhecimento

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// Tabela em PDF (spec 105): a leitura normal do pdftotext solta a coluna de valores longe do nome; a -layout mantém a
// linha. A página é tabela com ao menos linhasDeTabela linhas "nome, vão, valor", e só ela usa a -layout.
// shortcut: tabela só de palavras (sem nenhum valor) e a que divide a página com texto em colunas ficam na leitura
// normal; trocar por leitura com posição (pdftotext -bbox-layout) se aparecer tabela dessas lida errado.
const (
	linhasDeTabela   = 3
	celulaDeProsa    = 25 // duas células de texto deste tamanho na mesma linha são colunas de texto corrido
	separadorCelulas = " | "
)

var (
	vaoDeColuna = regexp.MustCompile(`\s*\|\s*|\s{2,}`)
	// cifraSolta é o "R$" alinhado à esquerda da coluna, longe do número dele.
	cifraSolta = regexp.MustCompile(`R\$\s+`)
	// valorForte é dinheiro, centavos ou percentual; valorSolto é número ou data, que também serve de rótulo da linha.
	valorForte = regexp.MustCompile(`^[-+(]?\s*(?:(?:R\$|US\$|€)\s*-?\d[\d.,]*|\d[\d.]*,\d{2}|\d[\d.,]*\s*%)\)?$`)
	valorSolto = regexp.MustCompile(`^[-+(]?\d[\d.,/-]*\)?$`)
)

// celulasDe separa a linha nos vãos de dois ou mais espaços ou nas barras; valores colados por um espaço só ("R$ 1,00
// 10%", coluna estreita) também são células.
func celulasDe(linha string) []string {
	linha = cifraSolta.ReplaceAllString(strings.ReplaceAll(linha, "\u00a0", " "), "R$$ ")
	var celulas []string
	for _, c := range vaoDeColuna.Split(strings.Trim(linha, " |\t\r\f"), -1) {
		celulas = append(celulas, valoresColados(c)...)
	}
	return celulas
}

// valoresColados separa a célula feita só de valores, com ao menos um forte; as outras voltam inteiras.
func valoresColados(celula string) []string {
	partes := strings.Fields(strings.ReplaceAll(celula, "R$ ", "R$"))
	if len(partes) < 2 || !slices.ContainsFunc(partes, valorForte.MatchString) ||
		slices.ContainsFunc(partes, func(p string) bool { return !valorForte.MatchString(p) && !valorSolto.MatchString(p) }) {
		return []string{celula}
	}
	for i, p := range partes {
		partes[i] = strings.Replace(p, "R$", "R$ ", 1)
	}
	return partes
}

// soValores é a linha sem palavra nenhuma, só com valores ou "-" de vazio.
func soValores(cs []string) bool {
	return slices.ContainsFunc(cs, valorForte.MatchString) &&
		!slices.ContainsFunc(cs, func(c string) bool { return !valorForte.MatchString(c) && c != "-" })
}

// juntarNomesQuebrados faz uma linha só do nome comprido que quebrou em volta dos valores centralizados na célula: um
// bloco entre linhas em branco com uma linha só de valores e o resto só de texto.
// shortcut: sem linha em branco entre as linhas da tabela não dá para saber de quem é o pedaço, e fica como está.
func juntarNomesQuebrados(linhas []string) []string {
	var saida, bloco []string
	fechar := func() {
		valores, nomes := "", []string{}
		for _, l := range bloco {
			switch cs := celulasDe(l); {
			case soValores(cs) && valores == "":
				valores = strings.TrimSpace(l)
			case len(cs) == 1 && ehTexto(cs[0]):
				nomes = append(nomes, cs[0])
			}
		}
		if valores != "" && len(nomes) > 0 && len(nomes) == len(bloco)-1 {
			bloco = []string{strings.Join(nomes, " ") + "  " + valores}
		}
		saida, bloco = append(saida, bloco...), nil
	}
	for _, l := range linhas {
		if strings.TrimSpace(l) != "" {
			bloco = append(bloco, l)
			continue
		}
		fechar()
		saida = append(saida, l)
	}
	fechar()
	return saida
}

func temLetra(s string) bool { return strings.ContainsFunc(s, unicode.IsLetter) }

// ehTexto é a célula com palavra; o "R$" do valor não conta.
func ehTexto(celula string) bool { return temLetra(celula) && !valorForte.MatchString(celula) }

// nomeComValor é a linha de tabela: começa pelo nome (ou número, ano, data) e tem valor numa das outras colunas.
func nomeComValor(cs []string) bool {
	return len(cs) > 1 && !valorForte.MatchString(cs[0]) &&
		(slices.ContainsFunc(cs[1:], valorForte.MatchString) || valorSolto.MatchString(cs[len(cs)-1]))
}

// colunasDeProsa é a linha com dois textos compridos lado a lado e nenhum valor.
func colunasDeProsa(cs []string) bool {
	longas := 0
	for _, c := range cs {
		if valorForte.MatchString(c) || valorSolto.MatchString(c) {
			return false
		}
		if len(c) >= celulaDeProsa && temLetra(c) {
			longas++
		}
	}
	return longas > 1
}

// comTabelas troca pela -layout só as páginas que têm tabela; as outras saem byte a byte da leitura normal.
func comTabelas(normal, layout string) string {
	paginas, doLayout := strings.Split(normal, "\f"), strings.Split(layout, "\f")
	if len(paginas) != len(doLayout) {
		return normal
	}
	for i, p := range doLayout {
		if t := paginaDeTabela(p); t != "" {
			paginas[i] = t
		}
	}
	return strings.Join(paginas, "\f")
}

// paginaDeTabela devolve a página da -layout com os vãos da tabela virando " | "; vazio se a página não é de tabela.
func paginaDeTabela(pagina string) string {
	linhas := juntarNomesQuebrados(strings.Split(strings.TrimRight(pagina, " \n"), "\n"))
	primeira, ultima := ondeEstaATabela(linhas)
	if primeira < 0 {
		return ""
	}
	var saida []string
	for i, l := range linhas {
		dentro := i >= primeira && i <= ultima
		switch cs := celulasDe(l); {
		case dentro && len(cs) > 1:
			saida = append(saida, strings.Join(cs, separadorCelulas))
		case dentro && strings.TrimSpace(l) == "" && i > primeira: // a tabela fica um bloco só
		default:
			saida = append(saida, strings.TrimSpace(l))
		}
	}
	return strings.Join(saida, "\n") + "\n"
}

// ondeEstaATabela devolve a primeira linha (a do cabeçalho das colunas) e a última; primeira -1 se a página não é de
// tabela ou é de texto em colunas.
func ondeEstaATabela(linhas []string) (primeira, ultima int) {
	primeira = -1
	nomeadas, prosa := 0, 0
	for i, l := range linhas {
		switch cs := celulasDe(l); {
		case nomeComValor(cs):
			if primeira < 0 {
				primeira = i
			}
			ultima = i
			nomeadas++
		case colunasDeProsa(cs):
			prosa++
		}
	}
	if nomeadas < linhasDeTabela || prosa >= linhasDeTabela {
		return -1, 0
	}
	for primeira > 0 && (strings.TrimSpace(linhas[primeira-1]) == "" || len(celulasDe(linhas[primeira-1])) > 1) {
		primeira--
	}
	return primeira, ultima
}

// valoresSemNome acha as linhas que são só valor, em sequência de três ou mais: tabela cujos nomes não saíram no texto.
// nomeadas são as linhas com nome e valor; texto, todas as que têm palavra.
func valoresSemNome(pagina string) (sem map[int]bool, nomeadas, texto int) {
	sem = map[int]bool{}
	var seguidas []int
	fechar := func() {
		if len(seguidas) >= linhasDeTabela {
			for _, i := range seguidas {
				sem[i] = true
			}
		}
		seguidas = nil
	}
	for i, l := range strings.Split(pagina, "\n") {
		if strings.TrimSpace(l) == "" {
			continue
		}
		cs := celulasDe(l)
		if soValores(cs) {
			seguidas = append(seguidas, i)
			continue
		}
		fechar()
		if nomeComValor(cs) {
			nomeadas++
		}
		if slices.ContainsFunc(cs, ehTexto) {
			texto++
		}
	}
	fechar()
	return sem, nomeadas, texto
}
