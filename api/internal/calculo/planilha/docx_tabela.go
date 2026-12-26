package planilha

import (
	"strconv"
	"strings"
)

// tabelaDoc é uma tabela do Word: cabeçalho Royal Deep Blue repetido a cada página, zebra clara, linha de total opcional.
type tabelaDoc struct {
	cab     []celulaDoc
	linhas  [][]celulaDoc
	total   []celulaDoc // nil = sem linha de total
	largura int
	semCab  bool // quadro sem cabeçalho (resumo)
}

// Margens internas da célula em twips: 0,1 cm dos lados, quase nada em cima e embaixo.
const (
	margemCelula     = "57"
	margemCelulaVert = "23"
)

// tabelaWord escreve a tabela com layout fixo e colunas na largura pedida pelo conteúdo.
func tabelaWord(b *strings.Builder, t tabelaDoc) {
	n := len(t.cab)
	if n == 0 && len(t.linhas) > 0 {
		n = len(t.linhas[0])
	}
	b.WriteString(`<w:tbl><w:tblPr><w:tblW w:w="` + strconv.Itoa(t.largura) + `" w:type="dxa"/><w:tblLayout w:type="fixed"/><w:tblBorders>`)
	for _, lado := range []string{"top", "left", "bottom", "right", "insideH", "insideV"} {
		b.WriteString(borda(lado, 4, corBorda))
	}
	b.WriteString(`</w:tblBorders><w:tblCellMar><w:top w:w="` + margemCelulaVert + `" w:type="dxa"/><w:left w:w="` + margemCelula +
		`" w:type="dxa"/><w:bottom w:w="` + margemCelulaVert + `" w:type="dxa"/><w:right w:w="` + margemCelula + `" w:type="dxa"/></w:tblCellMar></w:tblPr><w:tblGrid>`)
	larguras := largurasDasColunas(t, n)
	for _, w := range larguras {
		b.WriteString(`<w:gridCol w:w="` + strconv.Itoa(w) + `"/>`)
	}
	b.WriteString(`</w:tblGrid>`)
	if !t.semCab {
		linhaWord(b, t.cab, larguras, estiloLinha{extraTr: `<w:tblHeader/>`, fundo: corTitulo, presa: true})
	}
	for i, l := range t.linhas {
		fundo := ""
		if i%2 == 1 {
			fundo = corZebra
		}
		// a última linha fica presa ao total, para o total não abrir a página sozinho
		linhaWord(b, l, larguras, estiloLinha{fundo: fundo, presa: t.total != nil && i == len(t.linhas)-1})
	}
	if t.total != nil {
		linhaWord(b, t.total, larguras, estiloLinha{fundo: corTotal, bordaCel: borda("top", 12, corTitulo)})
	}
	b.WriteString(`</w:tbl>`)
	espaco(b)
}

// estiloLinha: extraTr vai no trPr, bordaCel no tcBorders de cada célula; presa mantém a linha na página da seguinte.
type estiloLinha struct {
	extraTr, fundo, bordaCel string
	presa                    bool
}

// linhaWord escreve uma linha que não quebra entre páginas.
func linhaWord(b *strings.Builder, l []celulaDoc, larguras []int, el estiloLinha) {
	b.WriteString(`<w:tr><w:trPr><w:cantSplit/>` + el.extraTr + `</w:trPr>`)
	for i, c := range l {
		b.WriteString(`<w:tc><w:tcPr><w:tcW w:w="` + strconv.Itoa(larguras[min(i, len(larguras)-1)]) + `" w:type="dxa"/>`)
		if el.bordaCel != "" {
			b.WriteString(`<w:tcBorders>` + el.bordaCel + `</w:tcBorders>`)
		}
		if el.fundo != "" {
			b.WriteString(`<w:shd w:val="clear" w:color="auto" w:fill="` + el.fundo + `"/>`)
		}
		b.WriteString(`<w:vAlign w:val="center"/></w:tcPr><w:p><w:pPr>`)
		if el.presa {
			b.WriteString(`<w:keepNext/>`)
		}
		b.WriteString(`<w:spacing w:before="0" w:after="0" w:line="240" w:lineRule="auto"/>`)
		alinhamento(b, c.e)
		marcaDeParagrafo(b, c.e)
		b.WriteString(`</w:pPr>`)
		trecho(b, c.texto, c.e)
		b.WriteString(`</w:p></w:tc>`)
	}
	b.WriteString(`</w:tr>`)
}

func borda(lado string, espessura int, cor string) string {
	return `<w:` + lado + ` w:val="single" w:sz="` + strconv.Itoa(espessura) + `" w:space="0" w:color="` + cor + `"/>`
}
