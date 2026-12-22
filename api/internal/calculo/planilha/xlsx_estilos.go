package planilha

import (
	"strconv"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// papel é o visual da célula; o formato de número vem do tipo e das casas do valor.
type papel int

// Papéis das células, com as cores da paleta (telas.md): cabeçalho Royal Deep Blue, total Ice Blue claro.
const (
	papelNormal papel = iota
	papelNegrito
	papelPrescrita
	papelCabecalho
	papelTotal
	papelTitulo
	papelSecao
	papelNota
	papelValor
)

// aparencia é a fonte, o fundo e a borda de cada papel (índices nas listas de estilosXML).
var aparencia = map[papel][3]int{
	papelNormal: {0, 0, 1}, papelNegrito: {1, 0, 1}, papelPrescrita: {2, 4, 1}, papelCabecalho: {3, 2, 1},
	papelTotal: {1, 3, 2}, papelTitulo: {4, 0, 0}, papelSecao: {5, 0, 0}, papelNota: {6, 0, 0}, papelValor: {0, 0, 1},
}

const (
	xmlFontes = `<fonts count="7"><font><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="11"/><name val="Calibri"/></font>` +
		`<font><i/><sz val="11"/><color rgb="FF808080"/><name val="Calibri"/></font><font><b/><sz val="11"/><color rgb="FFFFFFFF"/><name val="Calibri"/></font>` +
		`<font><b/><sz val="14"/><color rgb="FF001B7F"/><name val="Calibri"/></font><font><b/><sz val="11"/><color rgb="FF001B7F"/><name val="Calibri"/></font>` +
		`<font><i/><sz val="10"/><color rgb="FF595959"/><name val="Calibri"/></font></fonts>`
	xmlFundos = `<fills count="5"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill>` +
		`<fill><patternFill patternType="solid"><fgColor rgb="FF001B7F"/><bgColor indexed="64"/></patternFill></fill>` +
		`<fill><patternFill patternType="solid"><fgColor rgb="FFEAF5FE"/><bgColor indexed="64"/></patternFill></fill>` +
		`<fill><patternFill patternType="solid"><fgColor rgb="FFF2F2F2"/><bgColor indexed="64"/></patternFill></fill></fills>`
	cinzaFino = `style="thin"><color rgb="FFBFBFBF"/>`
	xmlBordas = `<borders count="3"><border><left/><right/><top/><bottom/><diagonal/></border>` +
		`<border><left ` + cinzaFino + `</left><right ` + cinzaFino + `</right><top ` + cinzaFino + `</top><bottom ` + cinzaFino + `</bottom><diagonal/></border>` +
		`<border><left ` + cinzaFino + `</left><right ` + cinzaFino + `</right><top style="medium"><color rgb="FF001B7F"/></top><bottom ` + cinzaFino + `</bottom><diagonal/></border></borders>`
)

// chaveXF identifica um estilo de célula: papel e código de formato ("" é Geral).
type chaveXF struct {
	papel   papel
	formato string
}

// estilos junta os estilos usados pelas folhas, na ordem em que aparecem; o 0 é o padrão do Excel.
type estilos struct {
	ordem   []chaveXF
	indice  map[chaveXF]int
	formato map[string]int
}

func novoEstilos() *estilos {
	return &estilos{indice: map[chaveXF]int{}, formato: map[string]int{}}
}

// id devolve o índice em cellXfs do estilo da célula, criando-o (e o formato) na primeira vez.
func (e *estilos) id(c celula) int {
	k := chaveXF{c.papel, formatoDe(c.tipo, c.valor)}
	if i, ok := e.indice[k]; ok {
		return i
	}
	e.ordem = append(e.ordem, k)
	e.indice[k] = len(e.ordem)
	if _, ok := e.formato[k.formato]; k.formato != "" && !ok {
		e.formato[k.formato] = 164 + len(e.formato)
	}
	return len(e.ordem)
}

// formatoDe é o código do formato do Excel para o tipo; percentual e fator com as casas que o motor gravou.
func formatoDe(tipo, v string) string {
	switch tipo {
	case motor.ValorMoeda:
		return `"R$" #,##0.00;-"R$" #,##0.00`
	case motor.ValorPercentual:
		return decimais("#,##0", max(casasDecimais(v), 2)) + "%"
	case motor.ValorFator:
		return decimais("0", casasDecimais(v))
	case tipoNumero:
		return decimais("#,##0", casasDecimais(v))
	case motor.ValorInteiro, motor.ValorDias:
		return "#,##0"
	case motor.ValorData:
		return "dd/mm/yyyy"
	case motor.ValorMes:
		return "mm/yyyy"
	}
	return ""
}

func decimais(inteira string, casas int) string {
	if casas == 0 {
		return inteira
	}
	return inteira + "." + strings.Repeat("0", casas)
}

// xml escreve o styles.xml com os formatos e os estilos registrados pelas folhas.
func (e *estilos) xml() string {
	var b strings.Builder
	b.WriteString(cabXML + `<styleSheet ` + nsMain + `><numFmts count="` + strconv.Itoa(len(e.formato)) + `">`)
	codigos := make([]string, len(e.formato))
	for f, id := range e.formato {
		codigos[id-164] = f
	}
	for i, f := range codigos {
		b.WriteString(`<numFmt numFmtId="` + strconv.Itoa(164+i) + `" formatCode="` + esc(f) + `"/>`)
	}
	b.WriteString(`</numFmts>` + xmlFontes + xmlFundos + xmlBordas)
	b.WriteString(`<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>`)
	b.WriteString(`<cellXfs count="` + strconv.Itoa(len(e.ordem)+1) + `"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>`)
	for _, k := range e.ordem {
		b.WriteString(e.xf(k))
	}
	b.WriteString(`</cellXfs><cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles></styleSheet>`)
	return b.String()
}

// xf é o estilo: texto alinhado em cima com quebra; número à direita; cabeçalho centralizado.
func (e *estilos) xf(k chaveXF) string {
	a := aparencia[k.papel]
	s := `<xf numFmtId="` + strconv.Itoa(e.formato[k.formato]) + `" fontId="` + strconv.Itoa(a[0]) + `" fillId="` + strconv.Itoa(a[1]) +
		`" borderId="` + strconv.Itoa(a[2]) + `" xfId="0" applyNumberFormat="1" applyFont="1" applyFill="1" applyBorder="1" applyAlignment="1">`
	switch {
	case k.papel == papelCabecalho:
		s += `<alignment horizontal="center" vertical="center" wrapText="1"/>`
	case k.papel == papelValor:
		s += `<alignment horizontal="left" vertical="top" wrapText="1" indent="1"/>`
	case k.papel == papelNota:
		s += `<alignment vertical="top" wrapText="1"/>`
	case k.papel == papelTitulo || k.papel == papelSecao:
		s += `<alignment vertical="top"/>`
	case k.formato == "":
		s += `<alignment horizontal="left" vertical="top" wrapText="1" indent="1"/>`
	default:
		s += `<alignment horizontal="right" vertical="top" indent="1"/>`
	}
	return s + `</xf>`
}
