package jornada

import "testing"

// Junho/2024 tem 20 dias de segunda a sexta, sem feriado nacional.
func TestJornadaTipo(t *testing.T) {
	c := contrato("2024-06-01", "2024-06-30")
	casos := []struct {
		nome, entrada, saida string
		rubrica, quer        string
	}{
		{"8h às 18h, 1 h de intervalo: 1 HE por dia", "08:00", "18:00", "horas_extras_50", "300.00"},
		{"22h às 6h: 7 h noturnas por dia com a prorrogação (Súm. 60 II)", "22:00", "06:00", "adicional_noturno", "320.00"},
		{"22h às 8h: a 9ª hora é HE noturna", "22:00", "08:00", "horas_extras_noturnas", "411.43"},
	}
	for _, k := range casos {
		e := Entrada{JornadaTipo: &JornadaTipo{Entrada: k.entrada, Saida: k.saida, IntervaloMinutos: 60, DiasPorSemana: 5}}
		ps := calcular(t, c, e)
		if v := valorDe(ps, k.rubrica, "2024-06"); v != k.quer {
			t.Errorf("%s: %s = %s, quer %s", k.nome, k.rubrica, v, k.quer)
		}
	}
	e := Entrada{JornadaTipo: &JornadaTipo{Entrada: "22:00", Saida: "08:00", IntervaloMinutos: 60, DiasPorSemana: 5}}
	if v := valorDe(calcular(t, c, e), "horas_extras_50", "2024-06"); v != "0.00" {
		t.Errorf("HE noturna não entra na HE diurna: %s", v)
	}
}

func TestEntradasImpossiveis(t *testing.T) {
	c := contrato("2024-06-01", "2024-06-30")
	jt := func(ent, sai string, intervalo, dias int) *JornadaTipo {
		return &JornadaTipo{Entrada: ent, Saida: sai, IntervaloMinutos: intervalo, DiasPorSemana: dias}
	}
	casos := []struct {
		e     Entrada
		chave string
	}{
		{Entrada{HorasExtras: []HorasDoMes{um("2024-07", "1", "", "", "")}}, "horasExtras[0].competencia"},
		{Entrada{HorasExtras: []HorasDoMes{um("2024-06", "1", "", "", ""), um("2024-06", "1", "", "", "")}}, "horasExtras[1].competencia"},
		{Entrada{HorasExtras: []HorasDoMes{um("2024-06", "-1", "", "", "")}}, "horasExtras[0].he50"},
		{Entrada{HorasExtras: []HorasDoMes{um("2024-06", "", "800", "", "")}}, "horasExtras[0].he100"},
		{Entrada{HorasExtras: []HorasDoMes{{Competencia: "2024-06", DiasUteis: 30, Repousos: 5}}}, "horasExtras[0].repousos"},
		{Entrada{HorasExtras: []HorasDoMes{um("2024-06", "1", "", "", "")}, JornadaTipo: jt("08:00", "18:00", 60, 5)}, "jornadaTipo"},
		{Entrada{JornadaTipo: jt("8h", "18:00", 60, 5)}, "jornadaTipo.entrada"},
		{Entrada{JornadaTipo: jt("08:00", "18:00", 60, 7)}, "jornadaTipo.diasPorSemana"},
		{Entrada{JornadaTipo: jt("08:00", "09:00", 60, 5)}, "jornadaTipo.intervaloMinutos"},
		{Entrada{PercentualHE50: r("40")}, "percentualHE50"},
		{Entrada{Divisor: -1}, "divisor"},
		{Entrada{IntervaloMinutos: 300}, "intervaloMinutos"},
		{Entrada{Fim: data("2024-07-15")}, "fim"},
		{Entrada{ParcelasHabituais: []ValorDoMes{{Competencia: "06/2024", Valor: r("1")}}}, "parcelasHabituais[0].competencia"},
		{Entrada{Periculosidade: &Periodo{Inicio: data("2024-06-20"), Fim: data("2024-06-10")}}, "periculosidade.fim"},
	}
	for _, k := range casos {
		_, _, err := Calcular(c, k.e)
		erroDeCampo(t, err, k.chave)
	}
}

func TestLimiteDeCompetencias(t *testing.T) {
	if _, _, err := Calcular(contrato("1975-01-01", "2024-12-31"), Entrada{IntervaloMinutos: 15}); err != nil {
		t.Fatalf("600 competências: %v", err)
	}
	_, _, err := Calcular(contrato("1974-12-01", "2024-12-31"), Entrada{})
	erroDeCampo(t, err, "periodo")
}

func TestParcelasHabituaisNaBase(t *testing.T) {
	e := Entrada{ParcelasHabituais: []ValorDoMes{{Competencia: "2024-06", Valor: r("440")}},
		HorasExtras: []HorasDoMes{um("2024-06", "10", "", "", "")}}
	if v := valorDe(calcular(t, contrato("2024-06-01", "2024-06-30"), e), "horas_extras_50", "2024-06"); v != "180.00" {
		t.Errorf("HE com comissões (Súm. 264) = %s, quer 180.00", v) // (2200 + 440) / 220 × 15
	}
}
