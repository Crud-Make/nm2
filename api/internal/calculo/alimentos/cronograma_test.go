package alimentos

import (
	"context"
	"errors"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

func TestCronogramaPercentualDoSalarioMinimo(t *testing.T) {
	ps := prestacoesDe(t, novoLeitor(t), novoPedido(t, nil))
	if len(ps) != 35 {
		t.Fatalf("prestações = %d, quer 35 (jan./2024 a nov./2026)", len(ps))
	}
	casos := []struct {
		i                       int
		vencimento, base, valor string
	}{
		{0, "2024-01-10", "1412", "423.60"},  // 30% de R$ 1.412,00
		{12, "2025-01-10", "1518", "455.40"}, // 30% de R$ 1.518,00
		{34, "2026-11-10", "1621", "486.30"}, // 30% de R$ 1.621,00
	}
	for _, c := range casos {
		x := ps[c.i]
		if formatar(x.vencimento) != c.vencimento || x.descricao != descPensao {
			t.Errorf("prestação %d: %s %s", c.i, formatar(x.vencimento), x.descricao)
		}
		conferir(t, "base "+c.vencimento, x.base, c.base)
		conferir(t, "devido "+c.vencimento, x.devido, c.valor)
	}
}

func TestVencimentoNoUltimoDiaDoMes(t *testing.T) {
	p := novoPedido(t, map[string]any{"diaVencimento": 31, "inicio": "2024-01-31", "fim": "2025-03-31"})
	want := map[string]string{"2024-02": "2024-02-29", "2024-04": "2024-04-30", "2025-02": "2025-02-28", "2025-03": "2025-03-31"}
	for _, v := range vencimentos(p) {
		if w, ok := want[mesDe(v).String()]; ok && formatar(v) != w {
			t.Errorf("vencimento de %s = %s, quer %s", mesDe(v), formatar(v), w)
		}
	}
	// início no meio do mês: a primeira prestação é o primeiro vencimento a partir dele
	p = novoPedido(t, map[string]any{"inicio": "2024-01-15"})
	if v := vencimentos(p)[0]; formatar(v) != "2024-02-10" {
		t.Errorf("primeiro vencimento = %s, quer 2024-02-10", formatar(v))
	}
}

// Tema 192: em % dos rendimentos, 13º (dezembro) e 1/3 de férias (mês informado) em parcelas próprias, por padrão.
func TestDecimoTerceiroEFeriasNosRendimentos(t *testing.T) {
	var rend []map[string]any
	for m := mesDe(dia("2025-01-01")); m <= mesDe(dia("2025-12-01")); m++ {
		rend = append(rend, map[string]any{"competencia": m.String(), "valor": "3000"})
	}
	rend[6]["valor"] = "3300" // julho
	base := map[string]any{"modalidade": percentualRendiment, "percentual": "20", "inicio": "2025-01-01",
		"fim": "2025-12-31", "rendimentos": rend, "mesFerias": 7}
	ps, err := cronograma(novoPedido(t, base), vencimentos(novoPedido(t, base)), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(ps) != 14 {
		t.Fatalf("prestações = %d, quer 12 + 13º + férias", len(ps))
	}
	conferir(t, "pensão de julho", ps[6].devido, "660")
	if ps[7].descricao != descFerias || formatar(ps[7].vencimento) != "2025-07-10" {
		t.Fatalf("depois de julho: %s %s", ps[7].descricao, formatar(ps[7].vencimento))
	}
	conferir(t, "1/3 de férias", ps[7].devido, "220") // 20% de 3.300/3
	if ps[13].descricao != desc13 || formatar(ps[13].vencimento) != "2025-12-10" {
		t.Fatalf("última: %s %s", ps[13].descricao, formatar(ps[13].vencimento))
	}
	conferir(t, "13º", ps[13].devido, "600")
	base["incide13"], base["incideFerias"] = false, false
	ps, _ = cronograma(novoPedido(t, base), vencimentos(novoPedido(t, base)), nil)
	if len(ps) != 12 {
		t.Errorf("sem 13º e férias: %d prestações, quer 12", len(ps))
	}
	delete(base, "rendimentos")
	if _, err := cronograma(novoPedido(t, base), vencimentos(novoPedido(t, base)), nil); campoDoErro(err) != "rendimentos" {
		t.Errorf("sem rendimento: erro %v, quer o campo rendimentos", err)
	}
}

// Em % do salário mínimo, o padrão é sem 13º e sem férias (B.8).
func TestSalarioMinimoSemDecimoPorPadrao(t *testing.T) {
	p := novoPedido(t, nil)
	if p.incide13 || p.incideFerias {
		t.Error("% do SM com 13º ou férias por padrão")
	}
}

func TestSalarioMinimoFaltandoRecusaAConta(t *testing.T) {
	l := novoLeitor(t)
	delete(l[motor.SerieSalarioMinimo], "2025-06")
	_, err := Novo().Calcular(context.Background(), motor.Entrada{Formulario: formularioBase(nil), Hoje: hojeDeTeste}, l)
	var ei *motor.ErroDeIndices
	if !errors.As(err, &ei) || len(ei.Faltando) != 1 || ei.Faltando[0].Serie != motor.SerieSalarioMinimo ||
		len(ei.Faltando[0].Meses) != 1 || ei.Faltando[0].Meses[0] != "2025-06" {
		t.Fatalf("erro = %v, quer salario_minimo 2025-06", err)
	}
}

func campoDoErro(err error) string {
	var ec *motor.ErroDeCampo
	if errors.As(err, &ec) {
		return ec.Campo
	}
	return ""
}
