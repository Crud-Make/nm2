package planilha

import (
	"strconv"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// blocoDeTitulo é o topo do documento: "Memória de cálculo" e o título do cálculo, em Royal Deep Blue, com fio embaixo.
func blocoDeTitulo(b *strings.Builder, tituloDoCalculo string) {
	b.WriteString(`<w:p><w:pPr><w:spacing w:before="0" w:after="40"/></w:pPr>`)
	trecho(b, "Memória de cálculo", estiloTexto{negrito: true, tamanho: 36, cor: corTitulo})
	b.WriteString(`</w:p><w:p><w:pPr><w:pBdr><w:bottom w:val="single" w:sz="12" w:space="4" w:color="` + corTitulo +
		`"/></w:pBdr><w:spacing w:before="0" w:after="200"/></w:pPr>`)
	trecho(b, tituloDoCalculo, estiloTexto{tamanho: 26, cor: corTitulo})
	b.WriteString(`</w:p>`)
}

// identificacao é a grade de duas colunas (rótulo e valor, duas vezes por linha) com o que veio preenchido.
func identificacao(b *strings.Builder, itens []motor.Item) {
	if len(itens) == 0 {
		return
	}
	rotulo := estiloTexto{negrito: true, tamanho: tamanhoTabela, cor: corRotulo}
	val := estiloTexto{tamanho: tamanhoTexto - 1}
	var linhas [][]celulaDoc
	for i := 0; i < len(itens); i += 2 {
		l := []celulaDoc{{itens[i].Rotulo, rotulo}, {formatar(itens[i].Tipo, itens[i].Valor), val}, {"", rotulo}, {"", val}}
		if i+1 < len(itens) {
			l[2].texto, l[3].texto = itens[i+1].Rotulo, formatar(itens[i+1].Tipo, itens[i+1].Valor)
		}
		linhas = append(linhas, l)
	}
	b.WriteString(`<w:tbl><w:tblPr><w:tblW w:w="` + strconv.Itoa(larguraRetrato) + `" w:type="dxa"/><w:tblLayout w:type="fixed"/>` +
		`<w:tblBorders>` + borda("insideH", 4, corBorda) + borda("bottom", 4, corBorda) + `</w:tblBorders><w:tblCellMar><w:top w:w="40" w:type="dxa"/>` +
		`<w:left w:w="0" w:type="dxa"/><w:bottom w:w="40" w:type="dxa"/><w:right w:w="113" w:type="dxa"/></w:tblCellMar></w:tblPr><w:tblGrid>`)
	larguras := []int{1600, 3219, 1600, 3219}
	for _, w := range larguras {
		b.WriteString(`<w:gridCol w:w="` + strconv.Itoa(w) + `"/>`)
	}
	b.WriteString(`</w:tblGrid>`)
	for _, l := range linhas {
		linhaWord(b, l, larguras, estiloLinha{})
	}
	b.WriteString(`</w:tbl>`)
	espaco(b)
}

// quadroResumo põe os itens de destaque numa faixa Ice Blue com o valor grande, e os demais numa tabela rótulo e valor.
func quadroResumo(b *strings.Builder, itens []motor.Item) {
	titulo(b, "Quadro-resumo")
	var destaques, demais []motor.Item
	for _, it := range itens {
		if it.Destaque {
			destaques = append(destaques, it)
		} else {
			demais = append(demais, it)
		}
	}
	for i := 0; i < len(destaques); i += destaquesPorFaixa {
		faixaDeDestaque(b, destaques[i:min(i+destaquesPorFaixa, len(destaques))])
	}
	if len(demais) == 0 {
		return
	}
	t := tabelaDoc{largura: larguraRetrato, semCab: true, linhas: make([][]celulaDoc, len(demais))}
	for i, it := range demais {
		t.linhas[i] = []celulaDoc{{it.Rotulo, estiloTexto{tamanho: tamanhoTexto - 2}},
			{formatar(it.Tipo, it.Valor), estiloTexto{tamanho: tamanhoTexto - 2, direita: aDireita(it.Tipo)}}}
	}
	t.cab = make([]celulaDoc, 2)
	tabelaWord(b, t)
}

// destaquesPorFaixa: mais que isto por linha aperta o valor grande.
const destaquesPorFaixa = 3

// faixaDeDestaque: uma célula por item (o total e, no criminal, as datas), rótulo pequeno e valor em 16 pt.
func faixaDeDestaque(b *strings.Builder, itens []motor.Item) {
	w := larguraRetrato / len(itens)
	b.WriteString(`<w:tbl><w:tblPr><w:tblW w:w="` + strconv.Itoa(larguraRetrato) + `" w:type="dxa"/><w:tblLayout w:type="fixed"/><w:tblBorders>` +
		borda("left", 24, corTitulo) + borda("insideV", 8, corBranco) + `</w:tblBorders><w:tblCellMar><w:top w:w="100" w:type="dxa"/>` +
		`<w:left w:w="170" w:type="dxa"/><w:bottom w:w="100" w:type="dxa"/><w:right w:w="170" w:type="dxa"/></w:tblCellMar></w:tblPr><w:tblGrid>`)
	for range itens {
		b.WriteString(`<w:gridCol w:w="` + strconv.Itoa(w) + `"/>`)
	}
	b.WriteString(`</w:tblGrid><w:tr><w:trPr><w:cantSplit/></w:trPr>`)
	for _, it := range itens {
		b.WriteString(`<w:tc><w:tcPr><w:tcW w:w="` + strconv.Itoa(w) + `" w:type="dxa"/><w:shd w:val="clear" w:color="auto" w:fill="` + corTotal + `"/></w:tcPr>`)
		b.WriteString(`<w:p><w:pPr><w:spacing w:before="0" w:after="20"/></w:pPr>`)
		trecho(b, it.Rotulo, estiloTexto{tamanho: tamanhoTabela, cor: corRotulo})
		b.WriteString(`</w:p><w:p><w:pPr><w:spacing w:before="0" w:after="0"/></w:pPr>`)
		trecho(b, formatar(it.Tipo, it.Valor), estiloTexto{negrito: true, tamanho: 32, cor: corTitulo})
		b.WriteString(`</w:p></w:tc>`)
	}
	b.WriteString(`</w:tr></w:tbl>`)
	espaco(b)
}
