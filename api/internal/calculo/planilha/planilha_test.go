package planilha

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

func TestFormatar(t *testing.T) {
	casos := []struct{ tipo, valor, quero string }{
		{motor.ValorMoeda, "1234.56", "R$ 1.234,56"},
		{motor.ValorMoeda, "1234567.5", "R$ 1.234.567,50"},
		{motor.ValorMoeda, "-12.3", "-R$ 12,30"},
		{motor.ValorMoeda, "0", "R$ 0,00"},
		{motor.ValorMoeda, "-0.001", "R$ 0,00"},
		{motor.ValorPercentual, "2.45", "2,45%"},
		{motor.ValorPercentual, "0.5", "0,50%"},
		{motor.ValorPercentual, "1.0423", "1,0423%"},
		{motor.ValorFator, "1.0512345", "1,0512345"},
		{motor.ValorInteiro, "12345", "12.345"},
		{motor.ValorDias, "36", "36"},
		{motor.ValorData, "2024-01-10", "10/01/2024"},
		{motor.ValorMes, "2024-01", "01/2024"},
		{motor.ValorTexto, "RPV", "RPV"},
		{motor.ValorMoeda, "abc", "abc"},
		{motor.ValorData, "", ""},
	}
	for _, c := range casos {
		if got := formatar(c.tipo, c.valor); got != c.quero {
			t.Errorf("formatar(%s, %q) = %q, quero %q", c.tipo, c.valor, got, c.quero)
		}
	}
}

func TestNomeDeAba(t *testing.T) {
	usados := map[string]bool{"resumo": true}
	for titulo, quero := range map[string]string{
		"Resumo":                               "Resumo (2)",
		"Verbas: rescisão/reflexos [art. 477]": "Verbas- rescisão-reflexos (art.",
		"":                                     "Tabela",
		"Parcelas mês a mês (prescrição: 5 anos)": "Parcelas mês a mês (prescrição-",
	} {
		got := nomeDeAba(titulo, usados)
		if got != quero || len([]rune(got)) > 31 {
			t.Errorf("nomeDeAba(%q) = %q, quero %q", titulo, got, quero)
		}
	}
}

// partes abre o zip e confere que cada XML é bem formado.
func partes(t *testing.T, b []byte) map[string]string {
	t.Helper()
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatalf("zip: %v", err)
	}
	p := map[string]string{}
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		conteudo, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		p[f.Name] = string(conteudo)
		if strings.HasSuffix(f.Name, ".xml") || strings.HasSuffix(f.Name, ".rels") {
			d := xml.NewDecoder(bytes.NewReader(conteudo))
			for {
				if _, err := d.Token(); err == io.EOF {
					break
				} else if err != nil {
					t.Fatalf("%s mal formado: %v", f.Name, err)
				}
			}
		}
	}
	return p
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
	mensal := p["xl/worksheets/sheet2.xml"]
	quero := []string{
		`<c r="C3" s="2"><v>1234.56</v></c>`,                  // moeda como número
		`<c r="E3" s="3"><v>0.0245</v></c>`,                   // 2,45% gravado 0.0245 com 0,00%
		`<c r="A3" s="7"><v>45292</v></c>`,                    // 01/2024 como data
		`<c r="B3" s="6"><v>45301</v></c>`,                    // 10/01/2024
		`<c r="C2" s="16"><v>1000.00</v></c>`,                 // prescrita: itálico cinza
		`<c r="C5" s="9"><f>SUM(C3:C4)</f><v>2469.12</v></c>`, // total sem a prescrita, cache = totais
		`<c r="F5" s="9"><f>SUM(F3:F4)</f><v>2633.90</v></c>`,
		`state="frozen"`,
	}
	for _, q := range quero {
		if !strings.Contains(mensal, q) {
			t.Errorf("aba mensal sem %s", q)
		}
	}
	if strings.Contains(mensal, `t="inlineStr"><is><t xml:space="preserve">1234.56`) {
		t.Error("moeda gravada como texto")
	}
	if !strings.Contains(p["xl/worksheets/sheet1.xml"], avisoFixo[:40]) {
		t.Error("Resumo sem o aviso fixo")
	}
	if !strings.Contains(p["xl/worksheets/sheet4.xml"], "<v>0.57</v>") || !strings.Contains(p["xl/worksheets/sheet5.xml"], "Por força do título") {
		t.Error("Índices ou Critérios incompletos")
	}
	if !strings.Contains(p["xl/worksheets/sheet6.xml"], "juros desde a citação em março") {
		t.Error("Observações sem o ajuste do Caco")
	}
}

func TestDocx(t *testing.T) {
	g := Novo(timbradoDeTeste{novoTimbrado(t)}, nil)
	b, mime, err := g.Gerar(context.Background(), pgtype.UUID{}, "docx", calculoDeExemplo())
	if err != nil || mime != MimeDOCX {
		t.Fatalf("Gerar docx: %v %s", err, mime)
	}
	p := partes(t, b)
	doc := p["word/document.xml"]
	for _, q := range []string{
		"Atrasados do INSS desde a DIB", "5001234-56.2024.4.04.7100", "30/11/2026", "Quadro-resumo", "R$ 2.633,90",
		"R$ 1.234,56", "2,45%", "10/01/2024", "01/2024", "1,0512345", "-R$ 12,30", "Critérios adotados", "(por força do título)",
		"Índices utilizados", "INPC (SGS 188)", "0,57", "Fundamentos", "EC 136/2025", "O juiz é rigoroso.",
		"juros desde a citação em março", avisoFixo, "<w:tblHeader/>", `<w:jc w:val="right"/>`,
		`<w:i/><w:iCs/><w:color w:val="808080"/>`, "Memória de cálculo", "Avisos", "Total",
	} {
		if !strings.Contains(doc, xmlTexto(q)) {
			t.Errorf("docx sem %q", q)
		}
	}
	if _, ok := p["word/media/timbrado.png"]; !ok || !strings.Contains(doc, "rIdCab") {
		t.Error("docx sem o timbrado")
	}
	if strings.Contains(doc, avisoCriminal) {
		t.Error("aviso criminal fora do criminal")
	}
}

// xmlTexto escapa o texto esperado como ele aparece no XML; marcação passa igual.
func xmlTexto(s string) string {
	if strings.HasPrefix(s, "<") || strings.HasPrefix(s, "w:") {
		return s
	}
	return esc(s)
}

type pdfQuebrado struct{}

func (pdfQuebrado) PDFDeDocx(context.Context, pgtype.UUID, []byte) ([]byte, error) {
	return nil, errors.New("soffice: passou do tempo")
}

func TestPDFIndisponivel(t *testing.T) {
	tb := timbradoDeTeste{}
	for nome, g := range map[string]*Gerador{"sem conversor": Novo(tb, nil), "soffice falhou": Novo(tb, pdfQuebrado{})} {
		if _, _, err := g.Gerar(context.Background(), pgtype.UUID{}, "pdf", calculoDeExemplo()); !errors.Is(err, motor.ErrPDFIndisponivel) {
			t.Errorf("%s: erro %v, quero ErrPDFIndisponivel", nome, err)
		}
	}
	if _, _, err := Novo(tb, nil).Gerar(context.Background(), pgtype.UUID{}, "odt", calculoDeExemplo()); err == nil {
		t.Error("formato desconhecido sem erro")
	}
}

func TestAvisoCriminal(t *testing.T) {
	c := calculoDeExemplo()
	c.Tipo = "criminal_execucao"
	corpo := corpoDocx(c)
	if !strings.Contains(corpo, esc(avisoCriminal)) {
		t.Error("criminal sem o aviso dos requisitos subjetivos")
	}
}
