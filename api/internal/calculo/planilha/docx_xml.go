package planilha

import (
	"strconv"
	"strings"
)

// Larguras úteis da página A4 em twips (margens de 2 cm das minutas): retrato e paisagem.
const (
	larguraRetrato  = 9638
	larguraPaisagem = 14570
)

// Cores do documento (paleta do NM 2.0, iguais às do Excel): Royal Deep Blue nos títulos e cabeçalhos, Ice Blue bem
// clara na zebra e no total, cinza nas bordas finas e na linha prescrita.
const (
	corTitulo    = "001B7F"
	corBranco    = "FFFFFF"
	corZebra     = "F4FAFE"
	corTotal     = "EAF5FE"
	corBorda     = "BFBFBF"
	corPrescrita = "808080"
	corRotulo    = "595959"
)

// Tamanhos em meios-pontos: texto corrido 10,5 pt; tabelas 8,5 pt (7,5 pt nas largas); títulos.
const (
	tamanhoTexto       = 21
	tamanhoTabela      = 17
	tamanhoTabelaLarga = 15
	tamanhoSecao       = 24
	tamanhoSubtitulo   = 21
)

// estiloTexto é a aparência de um trecho do Word; tamanho em meios-pontos (0 = tamanhoTexto) e cor em hex (""= preto).
type estiloTexto struct {
	negrito, italico, direita, centro bool
	tamanho                           int
	cor                               string
}

// celulaDoc é uma célula de tabela do Word, já formatada.
type celulaDoc struct {
	texto string
	e     estiloTexto
}

// paragrafo escreve um parágrafo de um trecho só, com 4 pt depois.
func paragrafo(b *strings.Builder, texto string, e estiloTexto) {
	b.WriteString(`<w:p><w:pPr><w:spacing w:before="0" w:after="80"/>`)
	alinhamento(b, e)
	b.WriteString(`</w:pPr>`)
	trecho(b, texto, e)
	b.WriteString(`</w:p>`)
}

// titulo é o título de seção: Royal Deep Blue, negrito, com fio embaixo, preso ao que vem depois.
func titulo(b *strings.Builder, texto string) {
	b.WriteString(`<w:p><w:pPr><w:keepNext/><w:pBdr><w:bottom w:val="single" w:sz="6" w:space="2" w:color="` + corTitulo +
		`"/></w:pBdr><w:spacing w:before="320" w:after="120"/></w:pPr>`)
	trecho(b, texto, estiloTexto{negrito: true, tamanho: tamanhoSecao, cor: corTitulo})
	b.WriteString(`</w:p>`)
}

// subtitulo é o título de uma tabela dentro da seção.
func subtitulo(b *strings.Builder, texto string) {
	b.WriteString(`<w:p><w:pPr><w:keepNext/><w:spacing w:before="200" w:after="80"/></w:pPr>`)
	trecho(b, texto, estiloTexto{negrito: true, tamanho: tamanhoSubtitulo, cor: corTitulo})
	b.WriteString(`</w:p>`)
}

// espaco é um parágrafo vazio pequeno, para separar uma tabela do que vem depois.
func espaco(b *strings.Builder) {
	b.WriteString(`<w:p><w:pPr><w:spacing w:before="0" w:after="0" w:line="160" w:lineRule="exact"/><w:rPr><w:sz w:val="8"/></w:rPr></w:pPr></w:p>`)
}

func alinhamento(b *strings.Builder, e estiloTexto) {
	switch {
	case e.direita:
		b.WriteString(`<w:jc w:val="right"/>`)
	case e.centro:
		b.WriteString(`<w:jc w:val="center"/>`)
	}
}

// marcaDeParagrafo dá à marca de parágrafo o tamanho do texto: sem ela, a célula vazia cresce com a fonte padrão.
func marcaDeParagrafo(b *strings.Builder, e estiloTexto) {
	t := strconv.Itoa(cmp0(e.tamanho, tamanhoTexto))
	b.WriteString(`<w:rPr><w:sz w:val="` + t + `"/><w:szCs w:val="` + t + `"/></w:rPr>`)
}

func trecho(b *strings.Builder, texto string, e estiloTexto) {
	b.WriteString(`<w:r><w:rPr><w:rFonts w:ascii="Calibri" w:hAnsi="Calibri" w:cs="Calibri"/>`)
	if e.negrito {
		b.WriteString(`<w:b/><w:bCs/>`)
	}
	if e.italico {
		b.WriteString(`<w:i/><w:iCs/>`)
	}
	if e.cor != "" {
		b.WriteString(`<w:color w:val="` + e.cor + `"/>`)
	}
	t := strconv.Itoa(cmp0(e.tamanho, tamanhoTexto))
	b.WriteString(`<w:sz w:val="` + t + `"/><w:szCs w:val="` + t + `"/>`)
	b.WriteString(`</w:rPr><w:t xml:space="preserve">` + esc(texto) + `</w:t></w:r>`)
}

// cmp0 devolve v, ou padrao quando v é zero.
func cmp0(v, padrao int) int {
	if v == 0 {
		return padrao
	}
	return v
}
