package alimentos

import (
	"math/big"
	"slices"
	"testing"
)

// blocos devolve os vencimentos de cada rito.
func blocos(t *testing.T, mudar map[string]any) map[string][]string {
	t.Helper()
	l := novoLeitor(t)
	for _, m := range []string{"2027-01", "2027-02"} {
		l["salario_minimo"][m] = big.NewRat(1621, 1)
	}
	p := novoPedido(t, mudar)
	ps := prestacoesDe(t, l, p)
	marcarLimites(p, ps)
	marcarPrescritas(p, ps)
	separarRitos(p, ps)
	out := map[string][]string{}
	for _, x := range ps {
		out[x.rito] = append(out[x.rito], formatar(x.vencimento))
	}
	return out
}

// Exemplo de B.7: 30% do SM, dia 10, ajuizamento em 15/12/2026.
func TestRitoExemploB7(t *testing.T) {
	b := blocos(t, map[string]any{"fim": "2027-02-28", "dataAjuizamento": "2026-12-15"})
	prisao := []string{"2026-10-10", "2026-11-10", "2026-12-10", "2027-01-10", "2027-02-10"}
	if !slices.Equal(b[ritoPrisao], prisao) {
		t.Errorf("PRISÃO = %v, quer %v", b[ritoPrisao], prisao)
	}
	pen := b[ritoPenhora]
	if len(pen) != 21 || pen[0] != "2025-01-10" || pen[len(pen)-1] != "2026-09-10" {
		t.Errorf("PENHORA = %v, quer 10/01/2025 a 10/09/2026", pen)
	}
	// 10/12/2024 + 2 anos = 10/12/2026, antes do ajuizamento: prescrita
	if len(b[""]) != 12 {
		t.Errorf("prescritas = %v, quer jan. a dez./2024", b[""])
	}
}

// A que vence no dia do ajuizamento não é "anterior" (CPC 528 §7º): entra como vincenda, no bloco da prisão,
// e as 3 anteriores são as de setembro a novembro.
func TestRitoVencimentoNoDiaDoAjuizamento(t *testing.T) {
	b := blocos(t, map[string]any{"fim": "2027-01-31", "dataAjuizamento": "2026-12-10"})
	prisao := []string{"2026-09-10", "2026-10-10", "2026-11-10", "2026-12-10", "2027-01-10"}
	if !slices.Equal(b[ritoPrisao], prisao) {
		t.Errorf("PRISÃO = %v, quer %v", b[ritoPrisao], prisao)
	}
	if last := b[ritoPenhora][len(b[ritoPenhora])-1]; last != "2026-08-10" {
		t.Errorf("última da PENHORA = %s, quer 2026-08-10", last)
	}
}

func TestRitoEscolhido(t *testing.T) {
	b := blocos(t, map[string]any{"rito": ritoPenhora})
	if len(b[ritoPrisao]) != 0 || len(b[ritoPenhora]) != 24 {
		t.Errorf("só penhora: %v", b)
	}
	b = blocos(t, map[string]any{"rito": ritoPrisao})
	if len(b[ritoPenhora]) != 0 || len(b[ritoPrisao]) != 3 || len(b[""]) != 32 {
		t.Errorf("só prisão: %v", b)
	}
}

// Sem ajuizamento, a referência é a data final do cálculo.
func TestRitoSemAjuizamento(t *testing.T) {
	b := blocos(t, map[string]any{"dataAjuizamento": nil})
	if want := []string{"2026-09-10", "2026-10-10", "2026-11-10"}; !slices.Equal(b[ritoPrisao], want) {
		t.Errorf("PRISÃO = %v, quer %v", b[ritoPrisao], want)
	}
}
