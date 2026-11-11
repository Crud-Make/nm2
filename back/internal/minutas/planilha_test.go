package minutas

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// montarXLSX escreve um .xlsx mínimo: workbook com as abas, rels, sharedStrings opcional e as abas pelo XML da sheetData.
func montarXLSX(t *testing.T, compartilhadas []string, abas ...string) []byte {
	t.Helper()
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	escrever := func(nome, conteudo string) {
		w, err := z.Create(nome)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(conteudo)); err != nil {
			t.Fatal(err)
		}
	}
	var sheets, rels strings.Builder
	// A ordem dos rIds é invertida de propósito: a 1ª aba do workbook não é a sheet1.xml.
	for i := range abas {
		n := len(abas) - i
		fmt.Fprintf(&sheets, `<sheet name="Aba%d" sheetId="%d" r:id="rId%d"/>`, i+1, i+1, n)
		fmt.Fprintf(&rels, `<Relationship Id="rId%d" Type="x" Target="worksheets/sheet%d.xml"/>`, n, n)
		escrever(fmt.Sprintf("xl/worksheets/sheet%d.xml", n), `<?xml version="1.0"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`+abas[i]+`</sheetData></worksheet>`)
	}
	escrever("xl/workbook.xml", `<?xml version="1.0"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>`+sheets.String()+`</sheets></workbook>`)
	escrever("xl/_rels/workbook.xml.rels", `<?xml version="1.0"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`+rels.String()+`</Relationships>`)
	if compartilhadas != nil {
		var sst strings.Builder
		for _, s := range compartilhadas {
			sst.WriteString("<si>" + s + "</si>")
		}
		escrever("xl/sharedStrings.xml", `<?xml version="1.0"?><sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">`+sst.String()+`</sst>`)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestLerPlanilhaCSV(t *testing.T) {
	casos := map[string]struct {
		arquivo []byte
		colunas []string
		linhas  [][]string
	}{
		"ponto e vírgula com BOM":             {append([]byte(bomUTF8), []byte("Nome;CPF\r\nAna;123\r\n;\r\nBia;456\r\n")...), []string{"Nome", "CPF"}, [][]string{{"Ana", "123"}, {"Bia", "456"}}},
		"vírgula e aspas":                     {[]byte("nome,endereco\n\"Ana\",\"Rua A, 1\"\n"), []string{"nome", "endereco"}, [][]string{{"Ana", "Rua A, 1"}}},
		"tab":                                 {[]byte("a\tb\n1\t2\n"), []string{"a", "b"}, [][]string{{"1", "2"}}},
		"Windows-1252":                        {[]byte("Nome;Situa\xe7\xe3o\nJo\xe3o;\x93ok\x94\n"), []string{"Nome", "Situação"}, [][]string{{"João", "“ok”"}}},
		"linha curta e longa":                 {[]byte("a;b;\n1\n2;3;4\n"), []string{"a", "b"}, [][]string{{"1", ""}, {"2", "3"}}},
		"cabeçalho depois de vazias e espaço": {[]byte("\n;;\n  a ; b \n x ;y\n"), []string{"a", "b"}, [][]string{{"x", "y"}}},
	}
	for nome, c := range casos {
		t.Run(nome, func(t *testing.T) {
			p, err := lerPlanilha(c.arquivo)
			if err != nil {
				t.Fatal(err)
			}
			if fmt.Sprint(p.Colunas) != fmt.Sprint(c.colunas) || fmt.Sprint(p.Linhas) != fmt.Sprint(c.linhas) {
				t.Errorf("leu %q %q, quero %q %q", p.Colunas, p.Linhas, c.colunas, c.linhas)
			}
		})
	}
}

func TestLerPlanilhaCortaCelula(t *testing.T) {
	p, err := lerPlanilha([]byte("a\n" + strings.Repeat("é", 600) + "\n"))
	if err != nil {
		t.Fatal(err)
	}
	if n := len([]rune(p.Linhas[0][0])); n != maxCelulaPlanilha {
		t.Errorf("célula com %d caracteres, quero %d", n, maxCelulaPlanilha)
	}
}

func TestLerPlanilhaXLSX(t *testing.T) {
	aba := `<row r="1"><c r="A1" t="s"><v>0</v></c><c r="C1" t="inlineStr"><is><t>Situação</t></is></c><c r="B1" t="s"><v>1</v></c></row>` +
		`<row r="3"><c r="A3" t="s"><v>2</v></c><c r="B3"><f>1+1</f><v>2</v></c><c r="C3" t="inlineStr"><is><r><t>em </t></r><r><t>dia</t></r></is></c></row>` +
		`<row r="4"><c r="A4"><v>45000</v></c></row>`
	xlsx := montarXLSX(t, []string{"<t>Nome</t>", "<r><t>Va</t></r><r><t>lor</t></r><rPh><t>x</t></rPh>", "<t>Ana</t>"}, aba, `<row><c t="inlineStr"><is><t>outra aba</t></is></c></row>`)
	p, err := lerPlanilha(xlsx)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(p.Colunas) != "[Nome Valor Situação]" {
		t.Errorf("colunas = %q", p.Colunas)
	}
	if fmt.Sprint(p.Linhas) != "[[Ana 2 em dia] [45000  ]]" {
		t.Errorf("linhas = %q", p.Linhas)
	}
}

func TestLerPlanilhaRecusa(t *testing.T) {
	larga := strings.Repeat("c;", 50) + "x\n1\n"
	var muitas strings.Builder
	muitas.WriteString("a\n")
	for i := range 201 {
		fmt.Fprintf(&muitas, "%d\n", i)
	}
	docx := bytes.Buffer{}
	zw := zip.NewWriter(&docx)
	if _, err := zw.Create("word/document.xml"); err != nil {
		t.Fatal(err)
	}
	_ = zw.Close()
	casos := map[string]struct {
		arquivo []byte
		quero   string
	}{
		"pdf":               {[]byte("%PDF-1.7 a;b"), string(errPlanilhaTipo)},
		"binário":           {[]byte("a;b\x00\x01"), string(errPlanilhaTipo)},
		"docx":              {docx.Bytes(), string(errPlanilhaTipo)},
		"zip quebrado":      {[]byte("PK\x03\x04lixo"), string(errPlanilhaNaoAbre)},
		"vazio":             {[]byte("\n ; \n"), string(errPlanilhaSemCabecalho)},
		"sem linhas":        {[]byte("a;b\n;\n"), string(errPlanilhaSemLinhas)},
		"mais de 200":       {[]byte(muitas.String()), string(errPlanilhaLinhas)},
		"mais de 50":        {[]byte(larga), string(errPlanilhaColunas)},
		"coluna sem nome":   {[]byte("a;;c\n1;2;3\n"), "A coluna 2 do cabeçalho está sem nome."},
		"repetida":          {[]byte("Endereço;ENDERECO\n1;2\n"), `A coluna "ENDERECO" aparece mais de uma vez no cabeçalho.`},
		"xlsx sem aba":      {montarXLSX(t, nil), string(errPlanilhaNaoAbre)},
		"xlsx string ruim":  {montarXLSX(t, []string{"<t>a</t>"}, `<row><c t="s"><v>7</v></c></row>`), string(errPlanilhaNaoAbre)},
		"xlsx XML quebrado": {montarXLSX(t, nil, `<row><c t="inlineStr"><is><t>a</is></c></row>`), string(errPlanilhaNaoAbre)},
		"xlsx coluna 60":    {montarXLSX(t, nil, `<row><c r="A1" t="inlineStr"><is><t>a</t></is></c><c r="BH1"><v>1</v></c></row>`), string(errPlanilhaColunas)},
	}
	for nome, c := range casos {
		t.Run(nome, func(t *testing.T) {
			_, err := lerPlanilha(c.arquivo)
			var inv planilhaInvalida
			if !errors.As(err, &inv) || string(inv) != c.quero {
				t.Errorf("erro = %v, quero %q", err, c.quero)
			}
		})
	}
}

func TestLerPlanilhaZipBomb(t *testing.T) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, nome := range []string{"xl/workbook.xml", "xl/grande.bin"} {
		w, err := z.Create(nome)
		if err != nil {
			t.Fatal(err)
		}
		if nome == "xl/grande.bin" {
			_, _ = w.Write(bytes.Repeat([]byte{0}, maxPartePlanilha+1))
		}
	}
	_ = z.Close()
	if buf.Len() > maxBytesPlanilha {
		t.Fatalf("o zip de teste tem %d bytes, passa dos 2 MB", buf.Len())
	}
	if _, err := lerPlanilha(buf.Bytes()); !errors.Is(err, errPlanilhaZipGrande) {
		t.Errorf("erro = %v, quero zip grande", err)
	}
}
