package rescisao

import (
	"testing"
)

// TestModalidades confere a matriz de trabalhista.md §2.1 no contrato do §10 (contas à mão em cada caso).
func TestModalidades(t *testing.T) {
	casos := []struct {
		nome, modalidade, aviso string
		quer                    map[string]string
	}{
		{"pedido sem cumprir o aviso", PedidoDemissao, AvisoNaoCumprido, map[string]string{
			RubricaSaldoSalario: "1500.00", RubricaDescontoAviso: "-3000.00", RubricaAvisoPrevio: "",
			RubricaDecimoTerceiro: "750.00", RubricaFeriasVencidas: "3000.00", RubricaFeriasProporcionais: "2500.00",
			RubricaTercoFerias: "1833.33", RubricaFGTSRescisorio: "180.00", RubricaMultaFGTS: ""}},
		{"justa causa", JustaCausa, AvisoIndenizado, map[string]string{
			RubricaSaldoSalario: "1500.00", RubricaAvisoPrevio: "", RubricaDecimoTerceiro: "",
			RubricaFeriasVencidas: "3000.00", RubricaFeriasProporcionais: "", RubricaTercoFerias: "1000.00",
			RubricaFGTSRescisorio: "120.00", RubricaMultaFGTS: ""}},
		{"acordo 484-A", Acordo484A, AvisoIndenizado, map[string]string{
			RubricaAvisoPrevio: "1800.00", RubricaDecimoTerceiro: "750.00", RubricaFeriasProporcionais: "2750.00",
			RubricaTercoFerias: "1916.67", RubricaFGTSRescisorio: "324.00", RubricaMultaFGTS: "1664.80"}},
		{"término do prazo", TerminoPrazo, AvisoIndenizado, map[string]string{
			RubricaAvisoPrevio: "", RubricaDecimoTerceiro: "750.00", RubricaFeriasProporcionais: "2500.00",
			RubricaTercoFerias: "1833.33", RubricaFGTSRescisorio: "180.00", RubricaMultaFGTS: "",
			RubricaIndenizacao479: ""}},
		{"indireta", RescisaoIndireta, AvisoIndenizado, map[string]string{
			RubricaAvisoPrevio: "3600.00", RubricaDecimoTerceiro: "1000.00", RubricaMultaFGTS: "3395.20"}},
		{"culpa recíproca", CulpaReciproca, AvisoIndenizado, map[string]string{
			RubricaAvisoPrevio: "1800.00", RubricaDecimoTerceiro: "375.00", RubricaFeriasVencidas: "3000.00",
			RubricaFeriasProporcionais: "1375.00", RubricaTercoFerias: "1458.33", RubricaFGTSRescisorio: "294.00",
			RubricaMultaFGTS: "1658.80"}},
		{"sem justa causa com aviso trabalhado", SemJustaCausa, AvisoTrabalhado, map[string]string{
			RubricaAvisoPrevio: "", RubricaDecimoTerceiro: "750.00", RubricaFeriasProporcionais: "2500.00",
			RubricaFGTSRescisorio: "180.00", RubricaMultaFGTS: "3272.00"}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			conferir(t, calcular(t, contrato(t, c.modalidade, c.aviso), exemplo(t)), c.quer)
		})
	}
}

// TestRescisaoAntecipada: metade dos 30 dias que faltavam para o termo (CLT art. 479), sem prejuízo dos 40% do FGTS
// (Decreto 99.684/1990, art. 14): 40% de 8.000 + 180.
func TestRescisaoAntecipada(t *testing.T) {
	e := exemplo(t)
	e.FimDoPrazo = data(t, "14/04/2025")
	conferir(t, calcular(t, contrato(t, RescisaoAntecipada, AvisoTrabalhado), e), map[string]string{
		RubricaIndenizacao479: "1500.00", RubricaAvisoPrevio: "", RubricaMultaFGTS: "3272.00", RubricaFGTSRescisorio: "180.00"})
}

// TestFaltasReduzemFerias: 10 faltas dão 24 dias; 20 faltas, 18 dias (CLT art. 130).
func TestFaltasReduzemFerias(t *testing.T) {
	e := exemplo(t)
	e.Ferias = append(e.Ferias, PeriodoDeFerias{Inicio: data(t, "02/05/2023"), Faltas: 10},
		PeriodoDeFerias{Inicio: data(t, "02/05/2024"), Faltas: 20})
	conferir(t, calcular(t, contrato(t, SemJustaCausa, AvisoIndenizado), e), map[string]string{
		RubricaFeriasVencidas: "2400.00", RubricaFeriasProporcionais: "1800.00", RubricaTercoFerias: "1400.00"})
	for _, c := range []struct{ faltas, dias int }{{5, 30}, {6, 24}, {14, 24}, {15, 18}, {23, 18}, {24, 12},
		{32, 12}, {33, 0}} {
		if got := diasDeDireito(c.faltas); got != c.dias {
			t.Errorf("%d faltas: %d dias, quer %d", c.faltas, got, c.dias)
		}
	}
}

// TestFeriasEmDobro: concessivo de 2023/24 acabou em 01/05/2025, antes da dispensa em 15/06/2025, sem gozo.
func TestFeriasEmDobro(t *testing.T) {
	c := contrato(t, SemJustaCausa, AvisoTrabalhado)
	c.Dispensa = data(t, "15/06/2025")
	e := exemplo(t)
	e.DataPagamentoRescisorias = data(t, "20/06/2025")
	ps := calcular(t, c, e)
	conferir(t, ps, map[string]string{RubricaFeriasVencidas: "9000.00", RubricaFeriasProporcionais: "250.00",
		RubricaTercoFerias: "3083.33"})
	dobro := false
	for _, p := range ps {
		dobro = dobro || (p.Rubrica == RubricaFeriasVencidas && p.Quantidade == "30 dias em dobro")
	}
	if !dobro {
		t.Error("faltou a linha de férias em dobro")
	}
}

// TestDecimoComQuinzeDias: o mês com 15 dias conta 1/12; com 14, não.
func TestDecimoComQuinzeDias(t *testing.T) {
	for _, c := range []struct{ dispensa, quer string }{{"15/02/2025", "500.00"}, {"14/02/2025", "250.00"}} {
		k := contrato(t, SemJustaCausa, AvisoTrabalhado)
		k.Dispensa = data(t, c.dispensa)
		conferir(t, calcular(t, k, exemplo(t)), map[string]string{RubricaDecimoTerceiro: c.quer})
	}
}
