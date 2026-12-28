package previdenciario

import (
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// A Portaria Interministerial MPS/MF 13/2026, Anexo I, publica o reajuste de jan./2026 por mês da DIB; o mês da
// DIB entra no INPC acumulado. Os 12 valores saem do INPC de 2025 (SGS 188).
func TestReajusteProporcionalDaPortaria2026(t *testing.T) {
	anexoI := []string{"3.90", "3.90", "2.38", "1.86", "1.38", "1.02", "0.79", "0.58", "0.79", "0.27", "0.24", "0.21"}
	s := &series{valores: novoLeitor(t), faltando: map[string]map[string]bool{}}
	janeiro, _ := lerMes("2026-01")
	for i, esperado := range anexoI {
		dib := mes(2025*12 + i)
		if got := texto(reajuste(s, dib, janeiro, true), 2, false); got != esperado {
			t.Errorf("DIB em %s: reajuste %s, a Portaria diz %s", dib, got, esperado)
		}
	}
	if s.erro() != nil {
		t.Fatal(s.erro())
	}
}

// Reajustes cheios de janeiro (INPC do ano anterior a 2 casas), como nas portarias anuais.
func TestReajusteIntegral(t *testing.T) {
	s := &series{valores: novoLeitor(t), faltando: map[string]map[string]bool{}}
	esperados := map[int]string{2020: "4.48", 2021: "5.45", 2022: "10.16", 2023: "5.93", 2024: "3.71", 2025: "4.77",
		2026: "3.90"}
	for ano, esperado := range esperados {
		janeiro := mes(ano * 12)
		if got := texto(reajuste(s, janeiro-5, janeiro, false), 2, false); got != esperado {
			t.Errorf("jan./%d: %s, esperava %s", ano, got, esperado)
		}
	}
}

// Piso pelo salário mínimo DO MÊS (SGS 1619): pega a troca de fev./2020 (1.039 → 1.045) e de maio/2023 (1.302 → 1.320).
func TestPisoDoSalarioMinimoDoMes(t *testing.T) {
	p := novoPedido(t, map[string]any{"dib": "2019-12-01", "rmi": "998.00", "dataFinal": "2023-12-31",
		"dataConta": "2023-12", "dataAjuizamento": "2024-01-10"})
	rendas, _ := rendasDe(t, novoLeitor(t), p)
	casos := []struct{ mes, renda, ajuste, reajuste string }{
		{"2019-12", "998.00", "", ""},
		{"2020-01", "1039.00", ajustePiso, "1.22"}, // 998 × 1,0122 = 1.010,18 < 1.039
		{"2020-02", "1045.00", ajustePiso, ""},
		{"2023-04", "1302.00", ajustePiso, ""},
		{"2023-05", "1320.00", ajustePiso, ""},
	}
	for _, c := range casos {
		x := rendaEm(t, rendas, c.mes)
		reaj := ""
		if x.reajuste != nil {
			reaj = texto(x.reajuste, 2, false)
		}
		if texto(x.mensal, 2, false) != c.renda || x.ajuste != c.ajuste || reaj != c.reajuste {
			t.Errorf("%s: renda %s %q reajuste %q; esperava %s %q %q", c.mes, texto(x.mensal, 2, false), x.ajuste,
				reaj, c.renda, c.ajuste, c.reajuste)
		}
	}
}

// Acima do piso, a renda segue a cadeia do INPC e o teto de 2026 (R$ 8.475,55) limita o reajuste.
func TestReajusteETeto(t *testing.T) {
	p := novoPedido(t, map[string]any{"dib": "2025-06-01", "rmi": "3000.00", "dataFinal": "2026-02-28"})
	rendas, _ := rendasDe(t, novoLeitor(t), p)
	if got := texto(rendaEm(t, rendas, "2026-01").mensal, 2, false); got != "3030.60" { // 3.000 × 1,0102
		t.Errorf("renda jan./2026 = %s, esperava 3030.60", got)
	}
	p = novoPedido(t, map[string]any{"dib": "2025-01-15", "rmi": "8400.00", "dataFinal": "2026-02-28"})
	rendas, _ = rendasDe(t, novoLeitor(t), p)
	x := rendaEm(t, rendas, "2026-02")
	if texto(x.mensal, 2, false) != "8475.55" {
		t.Errorf("teto: renda %s, esperava 8475.55", texto(x.mensal, 2, false))
	}
	if j := rendaEm(t, rendas, "2026-01"); j.ajuste != ajusteTeto {
		t.Errorf("jan./2026 sem marca de teto: %q", j.ajuste)
	}
}

// Ano sem teto conferido: não aplica e avisa.
func TestTetoNaoConferidoAvisa(t *testing.T) {
	l := novoLeitor(t)
	for m := mes(2010 * 12); m < mes(2012*12); m++ {
		l[motor.SerieINPC][m.String()] = r(t, "0.50")
		l[motor.SerieSalarioMinimo][m.String()] = r(t, "510.00")
	}
	p := novoPedido(t, map[string]any{"dib": "2010-05-01", "rmi": "1000.00", "dataFinal": "2011-03-31",
		"dataAjuizamento": "2012-01-10"})
	_, avisos := rendasDe(t, l, p)
	if len(avisos) != 1 || !strings.Contains(avisos[0], "2011") {
		t.Errorf("avisos %v", avisos)
	}
}

// D4: pro rata dias/30 no mês da DIB e no último mês; o último dia do mês vale 30.
func TestProRataNasPontas(t *testing.T) {
	casos := []struct {
		mudar            map[string]any
		primeiro, ultimo string
		diasIni, diasFim int
	}{
		{map[string]any{}, "1400.00", "2047.60", 21, 30}, // 2.000 × 1,0238 em jan./2026 (DIB em março)
		{map[string]any{"dataFinal": "2026-06-15"}, "1400.00", "1023.80", 21, 15},
		{map[string]any{"proRataPontas": "integral", "dataFinal": "2026-06-15"}, "2000.00", "2047.60", 30, 30},
	}
	for _, c := range casos {
		p := novoPedido(t, c.mudar)
		rendas, _ := rendasDe(t, novoLeitor(t), p)
		a, b := rendas[0], rendas[len(rendas)-1]
		if texto(a.devido, 2, false) != c.primeiro || a.dias != c.diasIni || b.dias != c.diasFim ||
			texto(b.devido, 2, false) != c.ultimo {
			t.Errorf("%v: DIB %s (%d dias), último %s (%d dias)", c.mudar, texto(a.devido, 2, false), a.dias,
				texto(b.devido, 2, false), b.dias)
		}
	}
}

// BPC: sempre 1 salário mínimo do mês, sem reajuste pelo INPC.
func TestAssistencialEhSalarioMinimo(t *testing.T) {
	p := novoPedido(t, map[string]any{"natureza": "assistencial", "rmi": nil, "dib": "2025-11-01"})
	rendas, _ := rendasDe(t, novoLeitor(t), p)
	if texto(rendaEm(t, rendas, "2025-12").mensal, 2, false) != "1518.00" ||
		texto(rendaEm(t, rendas, "2026-01").mensal, 2, false) != "1621.00" || rendaEm(t, rendas, "2026-01").reajuste != nil {
		t.Errorf("BPC fora do salário mínimo")
	}
}

// Auxílio-acidente é indenização (Lei 8.213/91, art. 86) e pode ser menor que o mínimo (Decreto 3.048/99, art. 42, par.
// único). DIB 01/12/2019, RMI de R$ 800,00: jan./2020 = 800,00 × 1,0122 = 809,76; jan./2021 = 809,76 × 1,0545 = 853,89.
// Sem a opção, o piso continua: R$ 998,00 em dez./2019.
func TestBeneficioAbaixoDoMinimo(t *testing.T) {
	mudar := map[string]any{"dib": "2019-12-01", "rmi": "800.00", "dataFinal": "2021-12-31",
		"dataAjuizamento": "2022-01-10"}
	comPiso, _ := rendasDe(t, novoLeitor(t), novoPedido(t, mudar))
	if x := rendaEm(t, comPiso, "2019-12"); texto(x.mensal, 2, false) != "998.00" || x.ajuste != ajustePiso {
		t.Errorf("sem a opção: renda %s %q, quero o piso de 998.00", texto(x.mensal, 2, false), x.ajuste)
	}
	mudar["podeSerMenorQueOMinimo"] = true
	semPiso, _ := rendasDe(t, novoLeitor(t), novoPedido(t, mudar))
	for m, quero := range map[string]string{"2019-12": "800.00", "2020-01": "809.76", "2021-01": "853.89", "2021-12": "853.89"} {
		if x := rendaEm(t, semPiso, m); texto(x.mensal, 2, false) != quero || x.ajuste != "" {
			t.Errorf("%s: renda %s %q, quero %s sem piso", m, texto(x.mensal, 2, false), x.ajuste, quero)
		}
	}
}

// A conta toda do auxílio-acidente: DIB 01/10/2025, RMI de R$ 800,00, até 31/12/2025. Três meses de 800,00 e 13º de
// 3/12 (200,00) = 2.600,00; com o piso sairiam 3 × 1.518,00 + 379,50 = 4.933,50, quase o dobro.
func TestAuxilioAcidenteNaConta(t *testing.T) {
	mudar := map[string]any{"dib": "2025-10-01", "rmi": "800.00", "dataFinal": "2025-12-31"}
	if got := *calcularComTudo(t, mudar).Tabelas[0].Totais["devido"]; got != "4933.50" {
		t.Errorf("com o piso, devido %s, quero 4933.50", got)
	}
	mudar["podeSerMenorQueOMinimo"] = true
	res := calcularComTudo(t, mudar)
	if got := *res.Tabelas[0].Totais["devido"]; got != "2600.00" {
		t.Errorf("sem o piso, devido %s, quero 2600.00", got)
	}
	for _, c := range res.Criterios {
		if c.Chave == "podeSerMenorQueOMinimo" && (c.Padrao || c.Fonte != fonteSemPiso) {
			t.Errorf("o quadro de critérios não mostra que o piso ficou de fora: %+v", c)
		}
	}
}
