package jornada

import (
	"testing"
)

func TestDivisor(t *testing.T) {
	casos := []struct {
		categoria string
		semanal   int
		quer      int64
	}{{"comum", 44, 220}, {"comum", 40, 200}, {"comum", 36, 180}, {"comum", 30, 150}, {"domestico", 44, 220},
		{"bancario_6h", 30, 180}, {"bancario_8h", 40, 220}}
	for _, c := range casos {
		d, _, ok := divisorPadrao(c.categoria, c.semanal)
		if !ok || d != c.quer {
			t.Errorf("%s %dh: divisor %d, quer %d", c.categoria, c.semanal, d, c.quer)
		}
	}
	k := contrato("2024-06-01", "2024-06-30")
	k.JornadaSemanal = 42
	_, _, err := Calcular(k, Entrada{})
	erroDeCampo(t, err, "jornadaSemanal")
	ps := calcular(t, k, Entrada{Divisor: 200, HorasExtras: []HorasDoMes{um("2024-06", "10", "", "", "")}})
	if v := valorDe(ps, "horas_extras_50", "2024-06"); v != "165.00" { // 2200/200 × 1,5 × 10
		t.Errorf("HE com divisor manual = %s", v)
	}
}

// Junho/2024: 25 dias úteis e 5 domingos, sem feriado nacional; hora de R$ 10.
func TestHorasExtrasDSREReflexos(t *testing.T) {
	ps := calcular(t, contrato("2024-06-01", "2024-06-30"), Entrada{HorasExtras: []HorasDoMes{um("2024-06", "10", "5", "", "")}})
	casos := []struct{ rubrica, comp, quer string }{
		{"horas_extras_50", "2024-06", "150.00"},
		{"horas_extras_100", "2024-06", "100.00"},
		{"dsr_horas_extras", "2024-06", "50.00"},        // 250 / 25 × 5
		{"reflexo_decimo_terceiro", "2024-13", "25.00"}, // (12 × 15 + 6 × 20) × 1/12
		{"reflexo_ferias", "2024-06", "33.33"},          // 300 × 1/12 × 4/3
		{"fgts_jornada", "2024-06", "26.00"},            // 8% de 300 (mês) + 8% de 25 (13º na rescisão)
	}
	for _, c := range casos {
		if v := valorDe(ps, c.rubrica, c.comp); v != c.quer {
			t.Errorf("%s %s = %s, quer %s", c.rubrica, c.comp, v, c.quer)
		}
	}
	he := achar(t, ps, "horas_extras_50", "2024-06")
	if !he.Vencimento.Equal(data("2024-07-01")) || !he.Salarial || !he.IncideFGTS || he.Quantidade != "10,00 h" {
		t.Errorf("HE: %+v", he)
	}
	if f := achar(t, ps, "reflexo_ferias", "2024-06"); f.IncideFGTS || f.Salarial || !f.Vencimento.Equal(data("2024-07-10")) {
		t.Errorf("férias indenizadas: %+v", f)
	}
	if valorDe(ps, "multa_fgts_jornada", "") != "0.00" || valorDe(ps, "reflexo_aviso_previo", "") != "0.00" {
		t.Error("pedido de demissão não tem multa nem aviso indenizado")
	}
	for _, x := range ps {
		if x.Rubrica == "fgts_jornada" && x.Competencia == "2024-06" && !x.Vencimento.Equal(data("2024-07-20")) &&
			!x.Vencimento.Equal(data("2024-07-10")) {
			t.Errorf("vencimento do FGTS: %s", x.Vencimento)
		}
	}
}

func TestFracaoDoDSRMajorado(t *testing.T) {
	casos := []struct {
		opcao, comp, quer string
	}{
		{"", "2023-02", "0"}, {"", "2023-03", "12/31"}, {"", "2023-04", "1"},
		{ReflexoDSRNunca, "2023-04", "0"}, {ReflexoDSRSempre, "2023-02", "1"},
	}
	for _, c := range casos {
		p, err := novoPedido(contrato("2023-01-01", "2023-06-30"), Entrada{ReflexoDSR: c.opcao})
		if err != nil {
			t.Fatal(err)
		}
		m, _ := lerMes(c.comp)
		if f := p.fracaoDSR(p.meses[m-mesDe(p.de)]); f.RatString() != c.quer {
			t.Errorf("%q %s: fração %s, quer %s", c.opcao, c.comp, f.RatString(), c.quer)
		}
	}
	_, _, err := Calcular(contrato("2023-01-01", "2023-06-30"), Entrada{ReflexoDSR: "talvez"})
	erroDeCampo(t, err, "reflexoDSR")
}

// O DSR de fevereiro/2023 não reflete no 13º; o de abril reflete.
func TestDSRMajoradoNoDecimo(t *testing.T) {
	he := func(comp string) []HorasDoMes {
		h := um(comp, "10", "", "", "")
		h.DiasUteis, h.Repousos = 20, 5
		return []HorasDoMes{h}
	}
	c := contrato("2023-01-01", "2023-12-31")
	antes := calcular(t, c, Entrada{Inicio: data("2023-02-01"), Fim: data("2023-02-28"), HorasExtras: he("2023-02")})
	depois := calcular(t, c, Entrada{Inicio: data("2023-04-01"), Fim: data("2023-04-30"), HorasExtras: he("2023-04")})
	// avos 12/12 do ano; média de 1 mês: 10 h (ou 12,5 h com o DSR) × 15 × 12/12
	if v := valorDe(antes, "reflexo_decimo_terceiro", "2023-13"); v != "150.00" {
		t.Errorf("13º antes de 20/03/2023 = %s, quer 150.00", v)
	}
	if v := valorDe(depois, "reflexo_decimo_terceiro", "2023-13"); v != "187.50" {
		t.Errorf("13º depois de 20/03/2023 = %s, quer 187.50", v)
	}
}
