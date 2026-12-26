package jornada

import (
	"testing"

	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// Doze meses de 10 HE por mês, com 25 úteis e 5 repousos informados: 12 h reflexas por mês (DSR depois de 2023).
func dozeMeses() []HorasDoMes {
	var hs []HorasDoMes
	for m := mesDe(data("2023-06-01")); m <= mesDe(data("2024-05-01")); m++ {
		h := um(m.String(), "10", "", "", "")
		h.DiasUteis, h.Repousos = 25, 5
		hs = append(hs, h)
	}
	return hs
}

func semJustaCausa() verba.Contrato {
	c := contrato("2023-06-01", "2024-05-31")
	c.Modalidade, c.Aviso, c.DiasDeAviso = "sem_justa_causa", "indenizado", 33
	return c
}

func TestReflexosPelaMediaFisica(t *testing.T) {
	ps := calcular(t, semJustaCausa(), Entrada{HorasExtras: dozeMeses()})
	casos := []struct{ rubrica, comp, quer string }{
		{"reflexo_decimo_terceiro", "2023-13", "105.00"}, // média 12 h × 15 × 7/12
		{"reflexo_decimo_terceiro", "2024-13", "90.00"},  // 5 meses, média 12 h; 6/12 com a projeção do aviso até 03/07
		{"reflexo_ferias", "2024-05", "240.00"},          // 12 h × 15 × 12/12 × 4/3, indenizadas
		{"reflexo_aviso_previo", "2024-05", "198.00"},    // 12 h × 15 × 33/30
		{"fgts_jornada", "2023-12", "22.80"},             // 8% de (180 do mês + 105 do 13º), vence 07/01/2024
		{"fgts_jornada", "2024-05", "37.44"},             // 8% de 180 (mês) + 8% de (90 + 198) na rescisão
		{"multa_fgts_jornada", "2024-05", "81.70"},       // 40% de 204,24
	}
	for _, c := range casos {
		if v := valorDe(ps, c.rubrica, c.comp); v != c.quer {
			t.Errorf("%s %s = %s, quer %s", c.rubrica, c.comp, v, c.quer)
		}
	}
	d := achar(t, ps, "reflexo_decimo_terceiro", "2023-13")
	if !d.Vencimento.Equal(data("2023-12-20")) || !d.Salarial || !d.IncideFGTS {
		t.Errorf("13º: %+v", d)
	}
	a := achar(t, ps, "reflexo_aviso_previo", "2024-05")
	if a.Salarial || a.Tributavel || !a.IncideFGTS || !a.Vencimento.Equal(data("2024-06-10")) {
		t.Errorf("aviso indenizado: %+v", a)
	}
	for _, x := range ps {
		if x.Rubrica == "fgts_jornada" && x.Competencia == "2023-12" && !x.Vencimento.Equal(data("2024-01-07")) {
			t.Errorf("FGTS de 12/2023 vence dia 7 (antes do FGTS Digital): %s", x.Vencimento)
		}
		if x.Rubrica == "fgts_jornada" && x.Competencia == "2024-02" && !x.Vencimento.Equal(data("2024-03-20")) {
			t.Errorf("FGTS de 02/2024 vence dia 20 (FGTS Digital): %s", x.Vencimento)
		}
	}
}

func TestReflexosPorModalidade(t *testing.T) {
	c := semJustaCausa()
	c.Modalidade = "justa_causa"
	ps := calcular(t, c, Entrada{HorasExtras: dozeMeses()})
	if valorDe(ps, "reflexo_aviso_previo", "") != "0.00" || valorDe(ps, "reflexo_decimo_terceiro", "2024-13") != "0.00" ||
		valorDe(ps, "multa_fgts_jornada", "") != "0.00" {
		t.Error("justa causa: sem aviso, sem 13º proporcional, sem multa")
	}
	if v := valorDe(ps, "reflexo_ferias", ""); v != "240.00" { // férias de 12/12 são vencidas, não proporcionais
		t.Errorf("justa causa: férias vencidas = %s", v)
	}
	c.Modalidade = "acordo_484A"
	ps = calcular(t, c, Entrada{HorasExtras: dozeMeses()})
	if v := valorDe(ps, "reflexo_aviso_previo", ""); v != "99.00" {
		t.Errorf("acordo: metade do aviso = %s", v)
	}
	if v := achar(t, ps, "multa_fgts_jornada", "2024-05"); v.Quantidade != "20%" {
		t.Errorf("acordo: multa de 20%%, veio %s", v.Quantidade)
	}
}

// Férias de aquisitivo com o concessivo vencido antes da dispensa: gozadas, salariais, com FGTS.
func TestFeriasGozadas(t *testing.T) {
	c := contrato("2022-01-01", "2024-06-30")
	ps := calcular(t, c, Entrada{Fim: data("2022-12-31"), HorasExtras: []HorasDoMes{um("2022-03", "12", "", "", "")}})
	f := achar(t, ps, "reflexo_ferias", "2023-12")
	// 12 meses no aquisitivo (11 com zero): média 1 h (sem DSR antes de 2023) × 15 × 4/3
	if f.Valor.FloatString(2) != "20.00" || !f.Salarial || !f.IncideFGTS || !f.Vencimento.Equal(data("2023-12-31")) {
		t.Errorf("férias gozadas: %+v", f)
	}
}
