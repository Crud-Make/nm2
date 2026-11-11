package financeiro

import (
	"bytes"
	"testing"
	"time"
)

func data(s string) time.Time {
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return d
}

func TestVariacaoPercentual(t *testing.T) {
	casos := []struct {
		atual, anterior int64
		quero           *int64
	}{
		{150000, 100000, ptr(50)}, {100, 300, ptr(-67)}, {400, 300, ptr(33)}, {500, 300, ptr(67)},
		{1335, 1000, ptr(34)}, {665, 1000, ptr(-34)}, {0, 100, ptr(-100)}, {100, 0, nil}, {100, -5, nil},
	}
	for _, c := range casos {
		got := variacaoPercentual(c.atual, c.anterior)
		if (got == nil) != (c.quero == nil) || (got != nil && *got != *c.quero) {
			t.Errorf("variacao(%d, %d) = %v, quero %v", c.atual, c.anterior, valor(got), valor(c.quero))
		}
	}
}

func TestPeriodos(t *testing.T) {
	casos := []struct{ periodo, dia, inicio, fim string }{
		{Mensal, "2026-02-15", "2026-02-01", "2026-02-28"},
		{Mensal, "2028-02-29", "2028-02-01", "2028-02-29"},
		{Semanal, "2026-11-01", "2026-10-26", "2026-11-01"}, // domingo fecha a semana
		{Semanal, "2026-11-02", "2026-11-02", "2026-11-08"},
	}
	for _, c := range casos {
		i := periodoDe(c.periodo, data(c.dia))
		if i.Inicio != data(c.inicio) || i.Fim != data(c.fim) {
			t.Errorf("%s %s = %v..%v", c.periodo, c.dia, i.Inicio, i.Fim)
		}
	}
	serie := serieAte(Mensal, periodoDe(Mensal, data("2026-03-10")), 4)
	if serie[0].Inicio != data("2025-12-01") || serie[3].Fim != data("2026-03-31") {
		t.Errorf("série = %v", serie)
	}
	if got := periodoDe(Mensal, data("2026-10-01")).pagoDe().UTC(); got != time.Date(2026, 10, 1, 3, 0, 0, 0, time.UTC) {
		t.Errorf("pagoDe = %v, quero meia-noite de SP", got)
	}
}

func TestReaisEPDF(t *testing.T) {
	for c, quero := range map[int64]string{0: "R$ 0,00", 5: "R$ 0,05", 123456789: "R$ 1.234.567,89", -150: "-R$ 1,50"} {
		if got := reais(c); got != quero {
			t.Errorf("reais(%d) = %q, quero %q", c, got, quero)
		}
	}
	if got := textoPDF("Ação (1) \\ ok €"); got != "A\xe7\xe3o \\(1\\) \\\\ ok ?" {
		t.Errorf("textoPDF = %q", got)
	}
	itens := make([]Recebivel, 120) // três páginas
	for i := range itens {
		itens[i] = Recebivel{Vencimento: "2026-11-03", Contato: Contato{Nome: "Maria"}, Descricao: "x", ValorCentavos: 100}
	}
	pdf := montarPDF(paginasDosRecebiveis(FiltroRecebiveis{De: data("2026-11-02"), Ate: data("2026-11-08")}, itens))
	if !bytes.HasPrefix(pdf, []byte("%PDF-1.4")) || !bytes.HasSuffix(pdf, []byte("%%EOF\n")) || !bytes.Contains(pdf, []byte("/Count 3")) {
		t.Errorf("pdf inválido: %q", pdf[:min(len(pdf), 200)])
	}
	if !bytes.Contains(pdf, []byte("R$ 120,00")) {
		t.Error("pdf sem o total")
	}
}

func ptr(n int64) *int64 { return &n }

func valor(p *int64) any {
	if p == nil {
		return nil
	}
	return *p
}
