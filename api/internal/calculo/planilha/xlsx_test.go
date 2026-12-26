package planilha

import (
	"context"
	"encoding/xml"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// visual é o que o styles.xml diz de um estilo de célula.
type visual struct {
	formato             string
	fonte, fundo, borda int
}

// estilosDoPacote lê cellXfs e numFmts do styles.xml gerado.
func estilosDoPacote(t *testing.T, styles string) []visual {
	t.Helper()
	var s struct {
		NumFmts []struct {
			ID     int    `xml:"numFmtId,attr"`
			Codigo string `xml:"formatCode,attr"`
		} `xml:"numFmts>numFmt"`
		Xfs []struct {
			Fmt   int `xml:"numFmtId,attr"`
			Fonte int `xml:"fontId,attr"`
			Fundo int `xml:"fillId,attr"`
			Borda int `xml:"borderId,attr"`
		} `xml:"cellXfs>xf"`
	}
	if err := xml.Unmarshal([]byte(styles), &s); err != nil {
		t.Fatal(err)
	}
	codigos := map[int]string{}
	for _, f := range s.NumFmts {
		codigos[f.ID] = f.Codigo
	}
	out := make([]visual, len(s.Xfs))
	for i, x := range s.Xfs {
		out[i] = visual{codigos[x.Fmt], x.Fonte, x.Fundo, x.Borda}
	}
	return out
}

// celulaDaFolha devolve o valor gravado e o visual da célula ref da folha.
func celulaDaFolha(t *testing.T, folha string, est []visual, ref string) (string, visual) {
	t.Helper()
	m := regexp.MustCompile(`<c r="` + ref + `" s="(\d+)"(?: t="inlineStr")?>(?:<v>([^<]*)</v>|<is><t[^>]*>([^<]*)</t></is>)`).FindStringSubmatch(folha)
	if m == nil {
		t.Fatalf("célula %s não achada", ref)
	}
	s, _ := strconv.Atoi(m[1])
	return m[2] + m[3], est[s]
}

func TestXLSX(t *testing.T) {
	b, mime, err := Novo(nil, nil).Gerar(context.Background(), pgtype.UUID{}, "xlsx", calculoDeExemplo())
	if err != nil || mime != MimeXLSX {
		t.Fatalf("Gerar xlsx: %v %s", err, mime)
	}
	p := partes(t, b)
	wb := p["xl/workbook.xml"]
	for _, nome := range []string{"Resumo", "Parcelas mês a mês (prescrição-", "Verbas- rescisão-reflexos (art.", "Índices", "Critérios adotados", "Observações"} {
		if !strings.Contains(wb, `name="`+nome+`"`) {
			t.Errorf("workbook sem a aba %q: %s", nome, wb)
		}
	}
	for _, q := range []string{`<definedName name="_xlnm.Print_Titles" localSheetId="1">'Parcelas mês a mês (prescrição-'!$1:$2</definedName>`,
		`<definedName name="_xlnm._FilterDatabase" localSheetId="1" hidden="1">'Parcelas mês a mês (prescrição-'!$A$2:$G$5</definedName>`} {
		if !strings.Contains(wb, strings.ReplaceAll(q, "'", "&#39;")) {
			t.Errorf("workbook sem %s", q)
		}
	}
	for nome, conteudo := range p {
		if strings.Contains(conteudo, "<f>") {
			t.Errorf("%s tem fórmula: o valor tem de ser o gravado pelo motor", nome)
		}
	}
	est := estilosDoPacote(t, p["xl/styles.xml"])
	conferirMensal(t, p["xl/worksheets/sheet2.xml"], est)
	conferirResumo(t, p["xl/worksheets/sheet1.xml"], est)
	if v, e := celulaDaFolha(t, p["xl/worksheets/sheet4.xml"], est, "E3"); v != "0.57" || e.formato != "#,##0.00" {
		t.Errorf("índice %s %q", v, e.formato)
	}
	if v, _ := celulaDaFolha(t, p["xl/worksheets/sheet5.xml"], est, "B4"); v != "0,5% a.m. (por força do título)" {
		t.Errorf("critério %q", v)
	}
	obs := p["xl/worksheets/sheet6.xml"]
	if !strings.Contains(obs, "juros desde a citação em março") || strings.Count(obs, avisoFixo[:40]) != 1 {
		t.Error("Observações sem o ajuste do Caco ou com o aviso fixo repetido")
	}
	if !strings.Contains(p["xl/worksheets/sheet3.xml"], `orientation="landscape" fitToWidth="1" fitToHeight="0"`) {
		t.Error("tabela de 9 colunas não imprime deitada na largura da página")
	}
}

// conferirMensal: tipos gravados como número com o formato certo, prescrita cinza, total do motor em destaque.
func conferirMensal(t *testing.T, folha string, est []visual) {
	t.Helper()
	moeda := `"R$" #,##0.00;-"R$" #,##0.00`
	quer := []struct{ ref, valor, formato string }{
		{"C4", "1234.56", moeda}, {"E4", "0.0245", "#,##0.00%"}, {"D4", "1.0512345", "0.0000000"},
		{"A4", "45292", "mm/yyyy"}, {"B4", "45301", "dd/mm/yyyy"}, {"C6", "2469.12", moeda}, {"F6", "2633.90", moeda},
	}
	for _, q := range quer {
		if v, e := celulaDaFolha(t, folha, est, q.ref); v != q.valor || e.formato != q.formato {
			t.Errorf("%s = %s %q, quer %s %q", q.ref, v, e.formato, q.valor, q.formato)
		}
	}
	if _, e := celulaDaFolha(t, folha, est, "A2"); e.fonte != 3 || e.fundo != 2 {
		t.Errorf("cabeçalho sem Royal Deep Blue e texto branco: %+v", e)
	}
	if _, e := celulaDaFolha(t, folha, est, "C3"); e.fonte != 2 || e.fundo != 4 {
		t.Errorf("prescrita sem o cinza: %+v", e)
	}
	if v, e := celulaDaFolha(t, folha, est, "A6"); v != "Total" || e.fonte != 1 || e.fundo != 3 || e.borda != 2 {
		t.Errorf("linha de total %q %+v", v, e)
	}
	for _, q := range []string{`<pane xSplit="1" ySplit="2" topLeftCell="B3" activePane="bottomRight" state="frozen"/>`,
		`<autoFilter ref="A2:G5"/>`, `<pageSetUpPr fitToPage="1"/>`, `orientation="portrait"`} {
		if !strings.Contains(folha, q) {
			t.Errorf("aba mensal sem %s", q)
		}
	}
}

func conferirResumo(t *testing.T, folha string, est []visual) {
	t.Helper()
	if v, _ := celulaDaFolha(t, folha, est, "A1"); v != "Memória de cálculo" {
		t.Errorf("título %q", v)
	}
	if !strings.Contains(folha, avisoFixo[:40]) || !strings.Contains(folha, "5001234-56.2024.4.04.7100") {
		t.Error("Resumo sem o aviso fixo ou sem o processo")
	}
	re := regexp.MustCompile(`<c r="(B\d+)" s="\d+"><v>2633.90</v>`).FindStringSubmatch(folha)
	if re == nil {
		t.Fatal("Resumo sem o total")
	}
	if _, e := celulaDaFolha(t, folha, est, re[1]); e.fundo != 3 || e.fonte != 1 {
		t.Errorf("total do resumo sem destaque: %+v", e)
	}
}

func TestFormatoDe(t *testing.T) {
	casos := []struct{ tipo, valor, quer string }{
		{motor.ValorPercentual, "2.45", "#,##0.00%"}, {motor.ValorPercentual, "0.123456", "#,##0.000000%"},
		{motor.ValorPercentual, "10", "#,##0.00%"}, {motor.ValorFator, "1.0512345", "0.0000000"}, {motor.ValorFator, "2", "0"},
		{motor.ValorInteiro, "12", "#,##0"}, {motor.ValorData, "2024-01-10", "dd/mm/yyyy"}, {motor.ValorTexto, "x", ""},
	}
	for _, c := range casos {
		if got := formatoDe(c.tipo, c.valor); got != c.quer {
			t.Errorf("formatoDe(%s, %s) = %q, quer %q", c.tipo, c.valor, got, c.quer)
		}
	}
}

// TestMedir: a coluna acompanha o conteúdo, o texto longo para no teto e a linha cresce para caber a quebra.
func TestMedir(t *testing.T) {
	longo := strings.Repeat("palavra ", 20)
	a := novaTabela("X", "Título bem comprido que não deve alargar a coluna A", "Data", "Texto")
	a.linha(celula{tipo: motor.ValorData, valor: "2024-01-10"}, texto(longo, papelNormal))
	a.medir()
	if a.larguras[0] >= 20 || a.larguras[1] != larguraTexto {
		t.Errorf("larguras %v", a.larguras)
	}
	if a.alturas[2] < 2*alturaLinha {
		t.Errorf("linha do texto longo com altura %v", a.alturas[2])
	}
}
