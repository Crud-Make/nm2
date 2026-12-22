package planilha

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strconv"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// SpreadsheetML mínimo escrito à mão (cenário 36): sem dependência nova, só o que o Excel e o LibreOffice exigem.
const (
	nsMain  = `xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"`
	nsRelX  = `xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"`
	nsPkg   = `xmlns="http://schemas.openxmlformats.org/package/2006/relationships"`
	tipoRel = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/"
	cabXML  = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`
	ctSheet = "application/vnd.openxmlformats-officedocument.spreadsheetml."
)

// proibidosEmAba são os caracteres que o Excel recusa no nome da folha.
var proibidosEmAba = strings.NewReplacer("[", "(", "]", ")", ":", "-", "*", "-", "?", "", "/", "-", `\`, "-")

func gerarXLSX(c motor.Calculo) ([]byte, error) {
	abas := []aba{abaResumo(c)}
	usados := map[string]bool{"resumo": true, "índices": true, "critérios adotados": true, "observações": true}
	for _, t := range c.Resultado.Tabelas {
		abas = append(abas, abaTabela(nomeDeAba(t.Titulo, usados), t))
	}
	abas = append(abas, abaIndices(c.Resultado), abaCriterios(c.Resultado), abaObservacoes(c))
	partes := map[string]string{
		"[Content_Types].xml":        tiposXLSX(len(abas)),
		"_rels/.rels":                cabXML + `<Relationships ` + nsPkg + `><Relationship Id="rId1" Type="` + tipoRel + `officeDocument" Target="xl/workbook.xml"/></Relationships>`,
		"xl/workbook.xml":            workbookXML(abas),
		"xl/_rels/workbook.xml.rels": relsWorkbook(len(abas)),
	}
	ordem := []string{"[Content_Types].xml", "_rels/.rels", "xl/workbook.xml", "xl/_rels/workbook.xml.rels", "xl/styles.xml"}
	e := novoEstilos()
	for i, a := range abas {
		nome := "xl/worksheets/sheet" + strconv.Itoa(i+1) + ".xml"
		partes[nome] = folhaXML(a, e)
		ordem = append(ordem, nome)
	}
	partes["xl/styles.xml"] = e.xml()
	return zipar(ordem, partes)
}

// nomeDeAba limpa o título da tabela para nome de folha: até 31 caracteres, sem os proibidos e sem repetir.
func nomeDeAba(titulo string, usados map[string]bool) string {
	base := strings.Trim(strings.TrimSpace(proibidosEmAba.Replace(titulo)), "'")
	if base == "" {
		base = "Tabela"
	}
	nome := corte(base, 31)
	for n := 2; usados[strings.ToLower(nome)]; n++ {
		sufixo := " (" + strconv.Itoa(n) + ")"
		nome = corte(base, 31-len(sufixo)) + sufixo
	}
	usados[strings.ToLower(nome)] = true
	return nome
}

func corte(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return strings.TrimSpace(string(r[:n]))
	}
	return s
}

func zipar(ordem []string, partes map[string]string) ([]byte, error) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, nome := range ordem {
		w, err := z.Create(nome)
		if err != nil {
			return nil, fmt.Errorf("planilha: criar %s: %w", nome, err)
		}
		if _, err := w.Write([]byte(partes[nome])); err != nil {
			return nil, fmt.Errorf("planilha: escrever %s: %w", nome, err)
		}
	}
	if err := z.Close(); err != nil {
		return nil, fmt.Errorf("planilha: fechar xlsx: %w", err)
	}
	return buf.Bytes(), nil
}

func tiposXLSX(n int) string {
	var b strings.Builder
	b.WriteString(cabXML + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">`)
	b.WriteString(`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/>`)
	b.WriteString(`<Override PartName="/xl/workbook.xml" ContentType="` + ctSheet + `sheet.main+xml"/>`)
	b.WriteString(`<Override PartName="/xl/styles.xml" ContentType="` + ctSheet + `styles+xml"/>`)
	for i := 1; i <= n; i++ {
		b.WriteString(`<Override PartName="/xl/worksheets/sheet` + strconv.Itoa(i) + `.xml" ContentType="` + ctSheet + `worksheet+xml"/>`)
	}
	return b.String() + `</Types>`
}

// workbookXML lista as folhas e, nas de tabela, o filtro e as linhas de título e cabeçalho repetidas na impressão.
func workbookXML(abas []aba) string {
	var b, nomes strings.Builder
	b.WriteString(cabXML + `<workbook ` + nsMain + ` ` + nsRelX + `><bookViews><workbookView activeTab="0"/></bookViews><sheets>`)
	for i, a := range abas {
		n := strconv.Itoa(i + 1)
		b.WriteString(`<sheet name="` + esc(a.nome) + `" sheetId="` + n + `" r:id="rId` + n + `"/>`)
		if !a.tabela {
			continue
		}
		folha := "'" + strings.ReplaceAll(a.nome, "'", "''") + "'!"
		local := `" localSheetId="` + strconv.Itoa(i) + `"`
		if a.fimFiltro > 1 {
			faixa := "$A$2:$" + letra(len(a.larguras)-1) + "$" + strconv.Itoa(a.fimFiltro)
			nomes.WriteString(`<definedName name="_xlnm._FilterDatabase` + local + ` hidden="1">` + esc(folha+faixa) + `</definedName>`)
		}
		nomes.WriteString(`<definedName name="_xlnm.Print_Titles` + local + `>` + esc(folha+"$1:$2") + `</definedName>`)
	}
	b.WriteString(`</sheets>`)
	if nomes.Len() > 0 {
		b.WriteString(`<definedNames>` + nomes.String() + `</definedNames>`)
	}
	b.WriteString(`</workbook>`)
	return b.String()
}

func relsWorkbook(n int) string {
	var b strings.Builder
	b.WriteString(cabXML + `<Relationships ` + nsPkg + `>`)
	for i := 1; i <= n; i++ {
		s := strconv.Itoa(i)
		b.WriteString(`<Relationship Id="rId` + s + `" Type="` + tipoRel + `worksheet" Target="worksheets/sheet` + s + `.xml"/>`)
	}
	b.WriteString(`<Relationship Id="rId` + strconv.Itoa(n+1) + `" Type="` + tipoRel + `styles" Target="styles.xml"/></Relationships>`)
	return b.String()
}
