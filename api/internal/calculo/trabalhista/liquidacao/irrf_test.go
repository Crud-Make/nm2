package liquidacao

import (
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// Pagamento em 10/06/2025 (Lei 15.191/2025): os juros da SELIC entram no total, nunca na base (OJ 400).
func TestIRRFAnosAnterioresERRA(t *testing.T) {
	ps := []verba.Parcela{
		tributavel("2024-01", "2024-02-01", "3000"),
		tributavel("2024-02", "2024-03-01", "3000"),
		tributavel("2024-13", "2024-12-20", "3000"),
		tributavel("2025-03", "2025-04-01", "3000"),
	}
	o := padroes()
	r := liquidar(t, leitorZero, contrato("2024-03-01", "2025-06-10"), ps, o)
	if !r.Totais.IRRFAplicou || len(r.IRRF) != 3 {
		t.Fatalf("IRRF = %+v, avisos %v", r.IRRF, r.Avisos)
	}
	// RRA, 2 meses: 6.000 até 7.502,10 (3.751,05 × 2) → 15% − 394,16 × 2 = 111,68
	igual(t, "base do RRA sem juros", r.IRRF[0].Base, "6000")
	igual(t, "RRA", r.IRRF[0].Imposto, "111.68")
	if r.IRRF[0].Meses != 2 {
		t.Errorf("meses = %d, quero 2", r.IRRF[0].Meses)
	}
	igual(t, "RRA do 13º", r.IRRF[1].Imposto, "55.84")            // 1 mês: 450 − 394,16
	igual(t, "tabela mensal de 2025", r.IRRF[2].Imposto, "55.84") // competência do ano do pagamento
	igual(t, "IRRF total", r.Totais.IRRF, "223.36")
	if r.Parcelas[0].Juros.Sign() <= 0 {
		t.Error("o caso precisa de juros para provar que eles ficam fora da base")
	}
	o.Dependentes = 1
	r = liquidar(t, leitorZero, contrato("2024-03-01", "2025-06-10"), ps[:2], o)
	// 6.000 − 189,59 × 2 = 5.620,82, até 5.653,30 → 7,5% − 182,16 × 2 = 57,2415
	igual(t, "RRA com dependente", r.IRRF[0].Imposto, "57.24")
}

func TestIRRFReducao2026(t *testing.T) {
	casos := []struct{ valor, reducao, imposto string }{
		{"4000", "224.51", "0"},      // até 5.000: a redução zera o imposto (22,5% − 675,49)
		{"6000", "179.75", "561.52"}, // 978,62 − 0,133145 × 6.000; imposto da tabela 741,27
		{"8000", "0", "1291.27"},     // acima de 7.350 não há redução
	}
	for _, c := range casos {
		o := padroes()
		o.DeduzirINSS = false
		r := liquidar(t, leitorZero, contrato("2026-02-01", "2026-03-10"), []verba.Parcela{tributavel("2026-01", "2026-02-01", c.valor)}, o)
		if len(r.IRRF) != 1 {
			t.Fatalf("IRRF = %+v, avisos %v", r.IRRF, r.Avisos)
		}
		igual(t, "redução de "+c.valor, r.IRRF[0].Reducao, c.reducao)
		igual(t, "imposto de "+c.valor, r.IRRF[0].Imposto, c.imposto)
	}
}

func TestIRRFRecusado(t *testing.T) {
	casos := []struct{ nome, ajuizamento, calculo, competencia, vencimento, aviso string }{
		{"RRA com a redução de 2026 em conferência", "2025-03-01", "2026-03-10", "2025-02", "2025-03-01", "Lei 15.270"},
		{"pagamento sem tabela conferida", "2015-02-01", "2015-03-10", "2015-01", "2015-02-01", "2015-03"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			o := padroes()
			r := liquidar(t, leitorZero, contrato(c.ajuizamento, c.calculo),
				[]verba.Parcela{tributavel(c.competencia, c.vencimento, "3000")}, o)
			if r.Totais.IRRFAplicou || len(r.IRRF) != 0 || !strings.Contains(strings.Join(r.Avisos, "|"), c.aviso) {
				t.Errorf("quero o IRRF recusado com aviso %q: %+v %v", c.aviso, r.IRRF, r.Avisos)
			}
			igual(t, "IRRF", r.Totais.IRRF, "0")
		})
	}
}
