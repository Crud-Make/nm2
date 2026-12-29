package conhecimento

import (
	"encoding/csv"
	"errors"
	"io"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

var (
	// reguaMarkdown é a linha "|---|---|" abaixo do cabeçalho.
	reguaMarkdown = regexp.MustCompile(`^[\s|:-]*-[\s|:-]*$`)
	// ano é número, mas vale como nome de coluna.
	ano = regexp.MustCompile(`^(?:19|20)\d{2}$`)
)

// dividirComTabelas é o dividirDocumento que não corta a tabela que não cabe num trecho no meio da linha: cada trecho
// dela começa com o título da seção e o cabeçalho (spec 105, item 4). Texto sem tabela assim sai igual ao do
// dividirDocumento.
func dividirComTabelas(texto string, maximo int) []string {
	normal := strings.ReplaceAll(texto, "\r\n", "\n")
	limite := maximo - sobreposicao - 1 // o parágrafo até aqui já fica inteiro no dividirDocumento
	if utf8.RuneCountInString(normal) <= limite {
		return dividirDocumento(texto, maximo)
	}
	if registros, celulas := registrosCSV(normal); registros != nil {
		cab := 0
		if ehCabecalho(celulas) {
			cab = 1
		}
		return trechosDaTabela("", registros[:cab], registros[cab:], func(string) bool { return false }, maximo)
	}
	linhas := strings.Split(normal, "\n")
	var trechos []string
	inicio := 0 // o que ainda não saiu
	for i := 0; i < len(linhas); {
		fim := fimDaTabela(linhas, i)
		if fim-i < linhasDeTabela || tamanhoDoParagrafo(linhas, i, fim) <= limite {
			i = max(fim, i+1)
			continue
		}
		titulo, antes := tituloDaTabela(linhas[:i], inicio)
		trechos = append(trechos, dividirDocumento(strings.Join(linhas[inicio:antes], "\n"), maximo)...)
		cab := linhasDoCabecalho(linhas[i:fim])
		trechos = append(trechos, trechosDaTabela(titulo, linhas[i:i+cab], linhas[i+cab:fim],
			func(l string) bool { return !linhaComBarras(l) }, maximo)...)
		i, inicio = fim, fim
	}
	if inicio == 0 {
		return dividirDocumento(texto, maximo)
	}
	return append(trechos, dividirDocumento(strings.Join(linhas[inicio:], "\n"), maximo)...)
}

// linhaComBarras é a linha de tabela no texto: ao menos duas células separadas por "|".
func linhaComBarras(l string) bool {
	cheias := 0
	for c := range strings.SplitSeq(l, "|") {
		if strings.TrimSpace(c) != "" {
			cheias++
		}
	}
	return cheias > 1
}

// fimDaTabela devolve a linha depois da tabela que começa em i (i se não há). Linha curta sem barras entre duas da
// tabela (subtítulo, número da página) continua nela; cabeçalho diferente numa página nova abre outra tabela.
func fimDaTabela(linhas []string, i int) int {
	if !linhaComBarras(linhas[i]) {
		return i
	}
	primeira := linhas[i]
	for i++; i < len(linhas); i++ {
		l := linhas[i]
		if linhaComBarras(l) {
			if strings.HasPrefix(l, "\f") && ehCabecalho(celulasDe(l)) && !mesmaLinha(l, primeira) {
				return i
			}
			continue
		}
		if strings.TrimSpace(l) == "" || utf8.RuneCountInString(l) > linhaCurta || tituloMarkdown.MatchString(l) ||
			i+1 == len(linhas) || !linhaComBarras(linhas[i+1]) {
			return i
		}
	}
	return i
}

func mesmaLinha(a, b string) bool { return strings.TrimSpace(a) == strings.TrimSpace(b) }

// tamanhoDoParagrafo mede o parágrafo onde a tabela está: é ele que o dividirDocumento corta quando não cabe.
func tamanhoDoParagrafo(linhas []string, de, ate int) int {
	for de > 0 && strings.TrimSpace(linhas[de-1]) != "" {
		de--
	}
	for ate < len(linhas) && strings.TrimSpace(linhas[ate]) != "" {
		ate++
	}
	return utf8.RuneCountInString(strings.Join(linhas[de:ate], "\n"))
}

// ehCabecalho diz se a linha dá nome às colunas: não tem valor, só palavras e anos.
func ehCabecalho(celulas []string) bool {
	return !slices.ContainsFunc(celulas, func(c string) bool {
		return valorForte.MatchString(c) || valorSolto.MatchString(c) && !ano.MatchString(c)
	})
}

// linhasDoCabecalho conta as linhas do cabeçalho: com a régua do Markdown, duas; tabela que já começa no valor, nenhuma.
func linhasDoCabecalho(tabela []string) int {
	if len(tabela) > 1 && reguaMarkdown.MatchString(tabela[1]) {
		return 2
	}
	if ehCabecalho(celulasDe(tabela[0])) {
		return 1
	}
	return 0
}

// tituloDaTabela junta o título Markdown mais próximo acima e a linha curta logo antes da tabela; antes é onde o texto
// que vem antes termina, sem a linha que já foi para o título.
func tituloDaTabela(acima []string, inicio int) (titulo string, antes int) {
	antes = len(acima)
	var partes []string
	for i := len(acima) - 1; i >= inicio; i-- {
		l := strings.TrimSpace(acima[i])
		if l == "" {
			continue
		}
		if utf8.RuneCountInString(l) <= linhaCurta || tituloMarkdown.MatchString(l) {
			partes, antes = append(partes, tituloDaTarefa(l)), i
		}
		break
	}
	if len(partes) > 0 && tituloMarkdown.MatchString(partes[0]) {
		return partes[0], antes
	}
	for i := min(antes, len(acima)) - 1; i >= 0; i-- {
		if tituloMarkdown.MatchString(acima[i]) {
			return strings.Join(append([]string{tituloDaTarefa(acima[i])}, partes...), "\n"), antes
		}
	}
	return strings.Join(partes, "\n"), antes
}

// trechosDaTabela enche os trechos linha a linha, cada um com o título, o subtítulo em que está e o cabeçalho; só a
// linha maior que o trecho é cortada.
func trechosDaTabela(titulo string, cab, linhas []string, ehSubtitulo func(string) bool, maximo int) []string {
	if utf8.RuneCountInString(strings.Join(cab, "\n")) > maximo { // cabeçalho que não cabe entra uma vez, como linha
		cab, linhas = nil, slices.Concat(cab, linhas)
	}
	comeco := func(subtitulo string) string {
		var b strings.Builder
		for _, l := range append([]string{titulo, subtitulo}, cab...) {
			if l = strings.TrimSpace(l); l != "" {
				b.WriteString(l + "\n")
			}
		}
		return b.String()
	}
	subtitulo, corpo := "", 0 // corpo: linhas no trecho atual, fora o começo
	atual := comeco("")
	var trechos []string
	fechar := func() {
		trechos = append(trechos, strings.TrimSuffix(atual, "\n"))
		atual, corpo = comeco(subtitulo), 0
	}
	for _, l := range linhas {
		l = strings.TrimSpace(l)
		if l == "" || len(cab) > 0 && mesmaLinha(l, cab[0]) { // cabeçalho repetido na página seguinte
			continue
		}
		espaco := max(maximo-utf8.RuneCountInString(comeco(subtitulo)), corpoMinimo)
		for _, pedaco := range cortar(l, espaco) {
			if corpo > 0 && utf8.RuneCountInString(atual)+utf8.RuneCountInString(pedaco) > maximo {
				fechar()
			}
			atual += pedaco + "\n"
			corpo++
		}
		if ehSubtitulo(l) {
			subtitulo = l
		}
	}
	if corpo > 0 || len(trechos) == 0 {
		fechar()
	}
	return trechos
}

// registrosCSV devolve cada registro como está no texto (com a quebra de linha entre aspas) e as células do primeiro.
// Só é CSV o texto em que todo registro tem o mesmo número de colunas.
func registrosCSV(texto string) (registros, primeiro []string) {
	for _, sep := range ";\t," {
		if registros, primeiro = registrosPor(texto, sep); registros != nil {
			return registros, primeiro
		}
	}
	return nil, nil
}

func registrosPor(texto string, sep rune) (registros, primeiro []string) {
	r := csv.NewReader(strings.NewReader(texto))
	r.Comma = sep
	for de := int64(0); ; {
		campos, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil || len(campos) < 2 {
			return nil, nil
		}
		if primeiro == nil {
			primeiro = campos
		}
		registros = append(registros, strings.TrimSpace(texto[de:r.InputOffset()]))
		de = r.InputOffset()
	}
	// Vírgula ou ponto e vírgula seguido de espaço é frase, não coluna.
	if len(registros) < linhasDeTabela || strings.Contains(registros[0], string(sep)+" ") {
		return nil, nil
	}
	return registros, primeiro
}
