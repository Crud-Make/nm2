package planilha

import (
	"encoding/xml"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Formatos de número por posição do tipo em posicaoDoTipo: Geral, moeda, percentual, fator, inteiro, data e mês.
var formatos = []int{0, 164, 10, 165, 3, 166, 167}

// posicaoDoTipo diz qual formato o tipo usa; tipo fora do mapa é texto (Geral).
var posicaoDoTipo = map[string]int{
	motor.ValorMoeda: 1, motor.ValorPercentual: 2, motor.ValorFator: 3, motor.ValorInteiro: 4, motor.ValorDias: 4,
	motor.ValorData: 5, motor.ValorMes: 6,
}

// diaZeroExcel é o dia 0 das datas do Excel no sistema 1900 (já com o 29/02/1900 que não existiu).
var diaZeroExcel = time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)

// estilo é o índice em cellXfs: 0 é o padrão; depois, 7 formatos para cada uma das 4 fontes.
func estilo(c celula) int {
	return 1 + c.fonte*len(formatos) + posicaoDoTipo[c.tipo]
}

// estilosXML: fontes normal, negrito, itálico cinza (prescrita) e negrito do cabeçalho, este com fundo cinza.
func estilosXML() string {
	var b strings.Builder
	b.WriteString(cabXML + `<styleSheet ` + nsMain + `><numFmts count="4">`)
	b.WriteString(`<numFmt numFmtId="164" formatCode="&quot;R$ &quot;#,##0.00;-&quot;R$ &quot;#,##0.00"/>`)
	b.WriteString(`<numFmt numFmtId="165" formatCode="0.000000"/><numFmt numFmtId="166" formatCode="dd/mm/yyyy"/><numFmt numFmtId="167" formatCode="mm/yyyy"/></numFmts>`)
	b.WriteString(`<fonts count="4"><font><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="11"/><name val="Calibri"/></font>`)
	b.WriteString(`<font><i/><sz val="11"/><color rgb="FF808080"/><name val="Calibri"/></font><font><b/><sz val="11"/><name val="Calibri"/></font></fonts>`)
	b.WriteString(`<fills count="3"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill>`)
	b.WriteString(`<fill><patternFill patternType="solid"><fgColor rgb="FFD9D9D9"/><bgColor indexed="64"/></patternFill></fill></fills>`)
	b.WriteString(`<borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders>`)
	b.WriteString(`<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>`)
	b.WriteString(`<cellXfs count="` + strconv.Itoa(1+4*len(formatos)) + `"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>`)
	for fonte := range 4 {
		preenchimento := "0"
		if fonte == fonteCabecalho {
			preenchimento = "2"
		}
		for i, f := range formatos {
			b.WriteString(`<xf numFmtId="` + strconv.Itoa(f) + `" fontId="` + strconv.Itoa(fonte) + `" fillId="` + preenchimento +
				`" borderId="0" xfId="0" applyNumberFormat="1" applyFont="1" applyFill="1" applyAlignment="1">`)
			if i == 0 {
				b.WriteString(`<alignment vertical="top" wrapText="1"/>`)
			} else {
				b.WriteString(`<alignment vertical="top"/>`)
			}
			b.WriteString(`</xf>`)
		}
	}
	b.WriteString(`</cellXfs><cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles></styleSheet>`)
	return b.String()
}

// folhaXML escreve a folha: cabeçalho congelado quando pedido, larguras e as células.
func folhaXML(a aba) string {
	var b strings.Builder
	b.WriteString(cabXML + `<worksheet ` + nsMain + ` ` + nsRelX + `><sheetViews><sheetView workbookViewId="0">`)
	if a.congelar {
		b.WriteString(`<pane ySplit="1" topLeftCell="A2" activePane="bottomLeft" state="frozen"/><selection pane="bottomLeft" activeCell="A2" sqref="A2"/>`)
	}
	b.WriteString(`</sheetView></sheetViews><sheetFormatPr defaultRowHeight="15"/>`)
	if len(a.larguras) > 0 {
		b.WriteString(`<cols>`)
		for i, w := range a.larguras {
			n := strconv.Itoa(i + 1)
			b.WriteString(`<col min="` + n + `" max="` + n + `" width="` + strconv.FormatFloat(w, 'f', 1, 64) + `" customWidth="1"/>`)
		}
		b.WriteString(`</cols>`)
	}
	b.WriteString(`<sheetData>`)
	for n, linha := range a.linhas {
		if len(linha) == 0 {
			continue
		}
		b.WriteString(`<row r="` + strconv.Itoa(n+1) + `">`)
		for i, c := range linha {
			celulaXML(&b, ref(i, n+1), c)
		}
		b.WriteString(`</row>`)
	}
	b.WriteString(`</sheetData></worksheet>`)
	return b.String()
}

// celulaXML grava número e data como número (com o formato do estilo), a soma como fórmula com cache, o resto como texto.
func celulaXML(b *strings.Builder, r string, c celula) {
	abre := `<c r="` + r + `" s="` + strconv.Itoa(estilo(c)) + `"`
	v, numero := valorExcel(c.tipo, c.valor)
	switch {
	case c.formula != "":
		b.WriteString(abre + `><f>` + esc(c.formula) + `</f>`)
		if numero {
			b.WriteString(`<v>` + v + `</v>`)
		}
		b.WriteString(`</c>`)
	case numero:
		b.WriteString(abre + `><v>` + v + `</v></c>`)
	case c.valor == "":
		b.WriteString(abre + `/>`)
	default:
		b.WriteString(abre + ` t="inlineStr"><is><t xml:space="preserve">` + esc(c.valor) + `</t></is></c>`)
	}
}

// valorExcel converte o valor do motor no número do Excel: percentual "2.45" vira 0.0245 (formato 0,00%), data e mês
// viram o número de dias desde 30/12/1899; texto e valor ilegível ficam fora (false).
func valorExcel(tipo, v string) (string, bool) {
	switch tipo {
	case motor.ValorMoeda, motor.ValorFator, motor.ValorInteiro, motor.ValorDias, tipoNumero:
		return v, reDecimal.MatchString(v)
	case motor.ValorPercentual:
		if !reDecimal.MatchString(v) {
			return "", false
		}
		r, _ := new(big.Rat).SetString(v)
		return strings.TrimSuffix(strings.TrimRight(r.Quo(r, big.NewRat(100, 1)).FloatString(casasDecimais(v)+2), "0"), "."), true
	case motor.ValorData, motor.ValorMes:
		layout := time.DateOnly
		if tipo == motor.ValorMes {
			layout = "2006-01"
		}
		t, err := time.Parse(layout, v)
		if err != nil {
			return "", false
		}
		return strconv.Itoa(int(t.Sub(diaZeroExcel).Hours() / 24)), true
	}
	return "", false
}

func esc(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s)) // strings.Builder nunca falha ao escrever
	return b.String()
}
