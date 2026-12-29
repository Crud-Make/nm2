package conhecimento

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// conferirTabela confere que cada linha saiu inteira uma vez e que todo trecho dela começa com o começo dado.
func conferirTabela(t *testing.T, trechos []string, comeco string, linhas []string) {
	t.Helper()
	da := 0
	for _, tr := range trechos {
		if !strings.Contains(tr, "Item 0") {
			continue
		}
		da++
		if !strings.HasPrefix(tr, comeco) || utf8.RuneCountInString(tr) > trechoMaximo {
			t.Errorf("trecho de %d caracteres começa com %.80q", utf8.RuneCountInString(tr), tr)
		}
	}
	if da < 2 {
		t.Fatalf("a tabela devia passar de um trecho: %q", trechos)
	}
	todas := strings.Split(strings.Join(trechos, "\n"), "\n")
	for _, l := range linhas {
		n := 0
		for _, x := range todas {
			if x == l {
				n++
			}
		}
		if n != 1 {
			t.Errorf("linha %q saiu %d vezes", l, n)
		}
	}
}

func linhasDe(formato string) []string {
	linhas := make([]string, 90)
	for i := range linhas {
		linhas[i] = fmt.Sprintf(formato, i, i)
	}
	return linhas
}

func TestFragmentar_TabelaGrandeRepeteTituloECabecalho(t *testing.T) {
	md := linhasDe("| Item 0%02d de exemplo | R$ %d,00 |")
	got := fragmentar("# Manual\n\nTexto antes.\n\n## Preços\n\n| Serviço | Valor |\n|---|---|\n" + strings.Join(md, "\n") + "\n\nTexto depois.")
	conferirTabela(t, got, "## Preços\n| Serviço | Valor |\n|---|---|\n| Item 0", md)
	if got[0] != "# Manual\nTexto antes." || got[len(got)-1] != "Texto depois." {
		t.Errorf("em volta da tabela: %q ... %q", got[0], got[len(got)-1])
	}

	csv := linhasDe(`Item 0%02d;"R$ %d,00"`)
	conferirTabela(t, fragmentar("Serviço;Valor\n"+strings.Join(csv, "\n")), "Serviço;Valor\nItem 0", csv)

	// A tabela do PDF segue na página seguinte, sem repetir o cabeçalho lá.
	pdf := linhasDe("Item 0%02d de exemplo | R$ %d,00")
	texto := "Tabela de serviços\nServiço | Valor\n" + strings.Join(pdf[:40], "\n") + "\n\fServiço | Valor\n" + strings.Join(pdf[40:], "\n") + "\n\f"
	conferirTabela(t, fragmentar(texto), "Tabela de serviços\nServiço | Valor\nItem 0", pdf)

	// Sem cabeçalho, a primeira linha de valor não vira cabeçalho das outras.
	conferirTabela(t, fragmentar("Preços\n"+strings.Join(pdf, "\n")), "Preços\nItem 0", pdf)
}

func TestFragmentar_LinhaMaiorQueOTrechoECortadaComCabecalho(t *testing.T) {
	longa := "Item longo | " + strings.Repeat("descrição ", 400)
	got := fragmentar("Serviço | Descrição\nUm | dois\n" + longa + "\nTrês | quatro")
	if len(got) < 4 {
		t.Fatalf("trechos = %d", len(got))
	}
	for _, tr := range got {
		if !strings.HasPrefix(tr, "Serviço | Descrição\n") || utf8.RuneCountInString(tr) > trechoMaximo {
			t.Errorf("trecho %.60q com %d", tr, utf8.RuneCountInString(tr))
		}
	}
	if tudo := semEspacos(strings.ReplaceAll(strings.Join(got, ""), "Serviço | Descrição\n", "")); !strings.Contains(tudo, semEspacos(longa)) {
		t.Error("a linha longa perdeu conteúdo")
	}
}

func TestFragmentar_SemTabelaGrandeSaiIgualAoDeAntes(t *testing.T) {
	prosa := strings.Repeat("O contrato vale por um ano, com renovação. A parte paga R$ 100,00 por mês; o resto segue a lei.\n", 40)
	for _, texto := range []string{
		prosa,
		strings.ReplaceAll(prosa, "\n", "\r\n\r\n"),
		"Cabeçalho A | B\nsó uma linha\n\n" + prosa,
		prosa + "\n\n| Serviço | Valor |\n|---|---|\n| Consulta | R$ 1,00 |\n\n" + prosa, // tabela que cabe inteira
		"a,b\n" + prosa,
		"Linha solta\f" + prosa + "\f",
	} {
		if got, quero := fragmentar(texto), dividirDocumento(texto, trechoMaximo); !slices.Equal(got, quero) {
			t.Errorf("%.40q mudou: %d trechos, eram %d", texto, len(got), len(quero))
		}
	}
}

func TestTextoDe_PlanilhaUmaLinhaPorLinha(t *testing.T) {
	quero := "Tabela de preços\nServiço | Avulso | Mensal\nConsulta |  | 90.5\nParecer | 200 | a/b"
	xlsx := zipCom(t, "xl/sharedStrings.xml", `<sst><si><t>Tabela de preços</t></si><si><t>Serviço</t></si><si><r><t>Consul</t></r><r><t>ta</t></r></si></sst>`,
		"xl/worksheets/sheet1.xml", `<worksheet><sheetData><row><c r="A1" t="s"><v>0</v></c></row>
		<row><c r="A2" t="s"><v>1</v></c><c r="B2" t="inlineStr"><is><t>Avulso</t></is></c><c r="C2" t="str"><f>X()</f><v>Mensal</v></c></row>
		<row><c r="A3" t="s"><v>2</v></c><c r="C3"><v>90.5</v></c><c r="D3"/></row>
		<row><c r="A4" t="inlineStr"><is><t>Parecer</t></is></c><c r="B4"><v>200</v></c><c r="C4" t="inlineStr"><is><t>a|b</t></is></c></row></sheetData></worksheet>`)
	ods := zipCom(t, "content.xml", `<office><body><spreadsheet><table><table-row><table-cell><p>Tabela de preços</p></table-cell></table-row>
		<table-row><table-cell><p>Serviço</p></table-cell><table-cell><p>Avulso</p></table-cell><table-cell><p>Mensal</p></table-cell></table-row>
		<table-row><table-cell><p>Consulta</p></table-cell><table-cell number-columns-repeated="1"/><table-cell><p>90.5</p></table-cell><table-cell number-columns-repeated="16000"/></table-row>
		<table-row><table-cell><p>Parecer</p></table-cell><table-cell><p>200</p></table-cell><table-cell><p>a|b</p></table-cell></table-row></table></spreadsheet></body></office>`)
	for nome, dados := range map[string][]byte{"xlsx": xlsx, "ods": ods} {
		texto, err := TextoDe(t.Context(), dados)
		if err != nil || strings.TrimSpace(texto) != quero {
			t.Errorf("%s = %q (%v)", nome, texto, err)
		}
	}
}
