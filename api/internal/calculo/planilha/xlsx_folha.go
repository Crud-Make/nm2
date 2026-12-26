package planilha

import (
	"encoding/xml"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// diaZeroExcel é o dia 0 das datas do Excel no sistema 1900 (já com o 29/02/1900 que não existiu).
var diaZeroExcel = time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)

// larguraDeitada é a soma das larguras (em caracteres) acima da qual a aba imprime deitada.
const larguraDeitada = 100

// folhaXML escreve a folha na ordem que o esquema do SpreadsheetML exige.
func folhaXML(a aba, e *estilos) string {
	var b strings.Builder
	b.WriteString(cabXML + `<worksheet ` + nsMain + ` ` + nsRelX + `><sheetPr><pageSetUpPr fitToPage="1"/></sheetPr>`)
	b.WriteString(`<sheetViews><sheetView workbookViewId="0"`)
	if a.tabela {
		b.WriteString(` showGridLines="0"><pane xSplit="1" ySplit="2" topLeftCell="B3" activePane="bottomRight" state="frozen"/>` +
			`<selection pane="topRight"/><selection pane="bottomLeft"/><selection pane="bottomRight" activeCell="B3" sqref="B3"/>`)
	} else {
		b.WriteString(` showGridLines="0">`)
	}
	b.WriteString(`</sheetView></sheetViews><sheetFormatPr defaultRowHeight="15"/><cols>`)
	for i, w := range a.larguras {
		n := strconv.Itoa(i + 1)
		b.WriteString(`<col min="` + n + `" max="` + n + `" width="` + strconv.FormatFloat(w, 'f', 1, 64) + `" customWidth="1"/>`)
	}
	b.WriteString(`</cols>`)
	dadosXML(&b, a, e)
	if a.fimFiltro > 1 {
		b.WriteString(`<autoFilter ref="` + a.faixaFiltro() + `"/>`)
	}
	mesclasXML(&b, a)
	b.WriteString(`<printOptions horizontalCentered="1"/><pageMargins left="0.4" right="0.4" top="0.5" bottom="0.6" header="0.3" footer="0.3"/>`)
	orientacao := "portrait"
	if a.tabela && soma(a.larguras) > larguraDeitada {
		orientacao = "landscape"
	}
	b.WriteString(`<pageSetup paperSize="9" orientation="` + orientacao + `" fitToWidth="1" fitToHeight="0"/>`)
	b.WriteString(`<headerFooter><oddFooter>&amp;L&amp;8&amp;A&amp;R&amp;8Página &amp;P de &amp;N</oddFooter></headerFooter></worksheet>`)
	return b.String()
}

func dadosXML(b *strings.Builder, a aba, e *estilos) {
	b.WriteString(`<sheetData>`)
	for n, linha := range a.linhas {
		if len(linha) == 0 {
			continue
		}
		b.WriteString(`<row r="` + strconv.Itoa(n+1) + `"`)
		if h, ok := a.alturas[n]; ok {
			b.WriteString(` ht="` + strconv.FormatFloat(h, 'f', 1, 64) + `" customHeight="1"`)
		}
		b.WriteString(`>`)
		for i, c := range linha {
			celulaXML(b, ref(i, n+1), c, e.id(c))
		}
		b.WriteString(`</row>`)
	}
	b.WriteString(`</sheetData>`)
}

// mesclasXML junta as colunas das linhas de nota, para o texto longo quebrar na largura da folha.
func mesclasXML(b *strings.Builder, a aba) {
	if len(a.mesclas) == 0 || len(a.larguras) < 2 {
		return
	}
	b.WriteString(`<mergeCells count="` + strconv.Itoa(len(a.mesclas)) + `">`)
	for _, n := range a.mesclas {
		b.WriteString(`<mergeCell ref="` + ref(0, n+1) + `:` + ref(len(a.larguras)-1, n+1) + `"/>`)
	}
	b.WriteString(`</mergeCells>`)
}

// faixaFiltro vai do cabeçalho (linha 2) à última linha de dados, sem a de total.
func (a aba) faixaFiltro() string {
	return ref(0, 2) + ":" + ref(len(a.larguras)-1, a.fimFiltro)
}

func soma(v []float64) float64 {
	t := 0.0
	for _, x := range v {
		t += x
	}
	return t
}

// celulaXML grava número e data como número (com o formato do estilo) e o resto como texto; nada de fórmula.
func celulaXML(b *strings.Builder, r string, c celula, estilo int) {
	abre := `<c r="` + r + `" s="` + strconv.Itoa(estilo) + `"`
	v, numero := valorExcel(c.tipo, c.valor)
	switch {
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
