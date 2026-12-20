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

// estiloTexto é a aparência de um trecho do Word; tamanho em meios-pontos (0 = o padrão, 11 pt).
type estiloTexto struct {
	negrito, italico, cinza, direita, centro bool
	tamanho                                  int
}

// celulaDoc é uma célula de tabela do Word, já formatada.
type celulaDoc struct {
	texto string
	e     estiloTexto
}

// paragrafo escreve um parágrafo de um trecho só.
func paragrafo(b *strings.Builder, texto string, e estiloTexto) {
	b.WriteString(`<w:p>`)
	propriedadesParagrafo(b, e, false)
	trecho(b, texto, e)
	b.WriteString(`</w:p>`)
}

// titulo é um parágrafo em negrito, maior, com espaço antes, que não fica sozinho no pé da página.
func titulo(b *strings.Builder, texto string, tamanho int) {
	b.WriteString(`<w:p><w:pPr><w:keepNext/><w:spacing w:before="240" w:after="120"/></w:pPr>`)
	trecho(b, texto, estiloTexto{negrito: true, tamanho: tamanho})
	b.WriteString(`</w:p>`)
}

// rotuloValor é "Rótulo: valor" com o rótulo em negrito.
func rotuloValor(b *strings.Builder, rotulo, valor string) {
	b.WriteString(`<w:p><w:pPr><w:spacing w:after="0"/></w:pPr>`)
	trecho(b, rotulo+": ", estiloTexto{negrito: true})
	trecho(b, valor, estiloTexto{})
	b.WriteString(`</w:p>`)
}

func propriedadesParagrafo(b *strings.Builder, e estiloTexto, celula bool) {
	b.WriteString(`<w:pPr>`)
	if celula {
		b.WriteString(`<w:spacing w:before="0" w:after="0"/>`)
	}
	switch {
	case e.direita:
		b.WriteString(`<w:jc w:val="right"/>`)
	case e.centro:
		b.WriteString(`<w:jc w:val="center"/>`)
	}
	b.WriteString(`</w:pPr>`)
}

func trecho(b *strings.Builder, texto string, e estiloTexto) {
	b.WriteString(`<w:r><w:rPr><w:rFonts w:ascii="Calibri" w:hAnsi="Calibri" w:cs="Calibri"/>`)
	if e.negrito {
		b.WriteString(`<w:b/>`)
	}
	if e.italico {
		b.WriteString(`<w:i/>`)
	}
	if e.cinza {
		b.WriteString(`<w:color w:val="808080"/>`)
	}
	if e.tamanho > 0 {
		t := strconv.Itoa(e.tamanho)
		b.WriteString(`<w:sz w:val="` + t + `"/><w:szCs w:val="` + t + `"/>`)
	}
	b.WriteString(`</w:rPr><w:t xml:space="preserve">` + esc(texto) + `</w:t></w:r>`)
}

// tabelaWord escreve uma tabela com bordas simples e o cabeçalho sombreado, repetido em cada página.
func tabelaWord(b *strings.Builder, cab []celulaDoc, linhas [][]celulaDoc, largura int) {
	n := max(len(cab), 1)
	b.WriteString(`<w:tbl><w:tblPr><w:tblW w:w="5000" w:type="pct"/><w:tblBorders>`)
	for _, lado := range []string{"top", "left", "bottom", "right", "insideH", "insideV"} {
		b.WriteString(`<w:` + lado + ` w:val="single" w:sz="4" w:space="0" w:color="808080"/>`)
	}
	b.WriteString(`</w:tblBorders><w:tblCellMar><w:left w:w="57" w:type="dxa"/><w:right w:w="57" w:type="dxa"/></w:tblCellMar></w:tblPr><w:tblGrid>`)
	for range n {
		b.WriteString(`<w:gridCol w:w="` + strconv.Itoa(largura/n) + `"/>`)
	}
	b.WriteString(`</w:tblGrid><w:tr><w:trPr><w:tblHeader/><w:cantSplit/></w:trPr>`)
	for _, c := range cab {
		celulaWord(b, c, true)
	}
	b.WriteString(`</w:tr>`)
	for _, l := range linhas {
		b.WriteString(`<w:tr><w:trPr><w:cantSplit/></w:trPr>`)
		for _, c := range l {
			celulaWord(b, c, false)
		}
		b.WriteString(`</w:tr>`)
	}
	b.WriteString(`</w:tbl><w:p/>`)
}

func celulaWord(b *strings.Builder, c celulaDoc, cabecalho bool) {
	b.WriteString(`<w:tc><w:tcPr>`)
	if cabecalho {
		b.WriteString(`<w:shd w:val="clear" w:color="auto" w:fill="D9D9D9"/>`)
	}
	b.WriteString(`</w:tcPr><w:p>`)
	propriedadesParagrafo(b, c.e, true)
	trecho(b, c.texto, c.e)
	b.WriteString(`</w:p></w:tc>`)
}
