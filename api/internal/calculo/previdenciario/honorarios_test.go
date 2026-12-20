package previdenciario

import (
	"math/big"
	"testing"
)

// Súmula 111: base = total atualizado das não prescritas com competência anterior ao mês da sentença.
func TestHonorariosPelaSentenca(t *testing.T) {
	p := novoPedido(t, map[string]any{"honorariosPercentual": "10", "dataSentenca": "2026-03-10"})
	m := func(s string) mes { x, _ := lerMes(s); return x }
	linhas := []linha{
		{competencia: "2025-12", ref: m("2025-12"), prescrita: true},
		{competencia: "2025-13", ref: m("2025-12")},
		{competencia: "2026-02", ref: m("2026-02")},
		{competencia: "2026-03", ref: m("2026-03")},
	}
	totais := map[string]*big.Rat{"2025-12": r(t, "999"), "2025-13": r(t, "500.10"), "2026-02": r(t, "1000.05"),
		"2026-03": r(t, "1000")}
	h := calcularHonorarios(p, linhas, totais)
	if texto(h.base, 2, true) != "1500.15" || texto(h.valor, 2, true) != "150.01" {
		t.Fatalf("base %s, honorários %s; esperava 1500.15 e 150.01 (truncado)", texto(h.base, 2, true),
			texto(h.valor, 2, true))
	}
	p = novoPedido(t, map[string]any{"honorariosPercentual": "10", "honorariosMarco": "acordao",
		"dataAcordao": "2026-04-01"})
	if h := calcularHonorarios(p, linhas, totais); texto(h.base, 2, true) != "2500.15" {
		t.Fatalf("base pelo acórdão %s, esperava 2500.15", texto(h.base, 2, true))
	}
	if calcularHonorarios(novoPedido(t, nil), linhas, totais) != nil {
		t.Fatal("sem percentual não há honorários")
	}
}

// RPV: até 60 salários mínimos do mês da conta (R$ 1.621,00 em 2026 → R$ 97.260,00).
func TestEnquadramentoRPV(t *testing.T) {
	sm := r(t, "1621.00")
	casos := []struct {
		total               string
		renuncia            bool
		enq, req, excedente string
	}{
		{"97260.00", false, enquadramentoRPV, "97260.00", "0.00"},
		{"97260.01", false, enquadramentoPrecatorio, "97260.01", "0.00"},
		{"100000.00", true, enquadramentoRPV, "97260.00", "2740.00"},
		{"50000.00", true, enquadramentoRPV, "50000.00", "0.00"},
	}
	for _, c := range casos {
		e := enquadrar(r(t, c.total), sm, c.renuncia)
		if texto(e.teto, 2, false) != "97260.00" || e.enquadramento != c.enq || texto(e.requisitado, 2, false) != c.req ||
			texto(e.excedente, 2, false) != c.excedente {
			t.Errorf("%s renúncia=%v: %s %s excedente %s", c.total, c.renuncia, e.enquadramento,
				texto(e.requisitado, 2, false), texto(e.excedente, 2, false))
		}
	}
}
