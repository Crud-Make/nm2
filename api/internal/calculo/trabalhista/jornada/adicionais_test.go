package jornada

import (
	"errors"
	"math/big"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

func TestNoturno(t *testing.T) {
	urbano := contrato("2024-06-01", "2024-06-30")
	rural := urbano
	rural.Categoria = "rural"
	casos := []struct {
		nome    string
		c       verba.Contrato
		e       Entrada
		rubrica string
		quer    string
	}{
		{"urbano: 7 h relógio = 8 fictas × 10 × 20%", urbano, Entrada{HorasExtras: []HorasDoMes{um("2024-06", "", "", "7", "")}}, "adicional_noturno", "16.00"},
		{"DSR do noturno: 16 / 25 × 5", urbano, Entrada{HorasExtras: []HorasDoMes{um("2024-06", "", "", "7", "")}}, "dsr_adicional_noturno", "3.20"},
		{"rural: 8 h × 10 × 25%, sem redução", rural, Entrada{HorasExtras: []HorasDoMes{um("2024-06", "", "", "8", "")}}, "adicional_noturno", "20.00"},
		{"pecuária informada", urbano, Entrada{Noturno: NoturnoPecuar, HorasExtras: []HorasDoMes{um("2024-06", "", "", "8", "")}}, "adicional_noturno", "20.00"},
		{"HE noturna: 8 fictas × 10 × 1,2 × 1,5 (OJ 97)", urbano, Entrada{HorasExtras: []HorasDoMes{um("2024-06", "", "", "", "7")}}, "horas_extras_noturnas", "144.00"},
	}
	for _, c := range casos {
		ps := calcular(t, c.c, c.e)
		if v := valorDe(ps, c.rubrica, "2024-06"); v != c.quer {
			t.Errorf("%s: %s", c.nome, v)
		}
	}
	_, _, err := Calcular(urbano, Entrada{Noturno: "lunar"})
	erroDeCampo(t, err, "noturno")
}

func smJunho() map[string]*big.Rat { return map[string]*big.Rat{"2024-06": r("1412")} }

func TestInsalubridadeSobreOSalarioMinimo(t *testing.T) {
	c := contrato("2024-06-01", "2024-06-30")
	e := Entrada{SalarioMinimo: smJunho(), Insalubridade: &Insalubridade{Grau: 20},
		HorasExtras: []HorasDoMes{um("2024-06", "10", "", "", "")}}
	ps := calcular(t, c, e)
	if v := valorDe(ps, "adicional_insalubridade", "2024-06"); v != "282.40" {
		t.Errorf("insalubridade = %s, quer 282.40", v)
	}
	if v := valorDe(ps, "horas_extras_50", "2024-06"); v != "169.25" { // (2200 + 282,40) / 220 × 1,5 × 10 (Súm. 139)
		t.Errorf("HE com insalubridade na base = %s", v)
	}
	e.Insalubridade = &Insalubridade{Grau: 40, Periodo: Periodo{Inicio: data("2024-06-16")}}
	if v := valorDe(calcular(t, c, e), "adicional_insalubridade", "2024-06"); v != "282.40" { // 40% × 1412 × 15/30
		t.Errorf("insalubridade de meio mês = %s", v)
	}
	e.SalarioMinimo = nil
	_, _, err := Calcular(c, e)
	var ei *motor.ErroDeIndices
	if !errors.As(err, &ei) || ei.Faltando[0].Serie != motor.SerieSalarioMinimo || ei.Faltando[0].Meses[0] != "2024-06" {
		t.Errorf("sem salário mínimo: %v", err)
	}
	e.Insalubridade = &Insalubridade{Grau: 30}
	_, _, err = Calcular(c, e)
	erroDeCampo(t, err, "insalubridade.grau")
}

func TestPericulosidadeENaoCumulacao(t *testing.T) {
	c := contrato("2024-06-01", "2024-06-30")
	ps := calcular(t, c, Entrada{Periculosidade: &Periodo{}, HorasExtras: []HorasDoMes{um("2024-06", "10", "", "", "")}})
	if v := valorDe(ps, "adicional_periculosidade", "2024-06"); v != "660.00" {
		t.Errorf("periculosidade = %s", v)
	}
	if v := valorDe(ps, "horas_extras_50", "2024-06"); v != "195.00" { // (2200 + 660) / 220 × 15 (Súm. 132)
		t.Errorf("HE com periculosidade = %s", v)
	}
	_, _, err := Calcular(c, Entrada{SalarioMinimo: smJunho(), Insalubridade: &Insalubridade{Grau: 10}, Periculosidade: &Periodo{}})
	erroDeCampo(t, err, "periculosidade")
	separados := Entrada{SalarioMinimo: smJunho(), Insalubridade: &Insalubridade{Grau: 10, Periodo: Periodo{Fim: data("2024-06-10")}},
		Periculosidade: &Periodo{Inicio: data("2024-06-11")}}
	if _, _, err := Calcular(c, separados); err != nil {
		t.Errorf("períodos separados não cumulam: %v", err)
	}
}

func TestIntervaloSuprimido(t *testing.T) {
	ps := calcular(t, contrato("2024-06-01", "2024-06-30"), Entrada{IntervaloMinutos: 30})
	x := achar(t, ps, "intervalo_intrajornada", "2024-06")
	if x.Valor.FloatString(2) != "187.50" || x.Salarial || x.Tributavel || x.IncideFGTS { // 25 dias × 0,5 h × 15
		t.Errorf("intervalo pós-Reforma: %+v", x)
	}
	ps = calcular(t, contrato("2017-06-01", "2017-06-30"), Entrada{IntervaloMinutos: 30})
	x = achar(t, ps, "intervalo_intrajornada", "2017-06")
	if x.Valor.FloatString(2) != "390.00" || !x.Salarial || !x.IncideFGTS { // 26 dias × 1 h × 15 (Súm. 437)
		t.Errorf("intervalo antes da Reforma: %+v", x)
	}
}
