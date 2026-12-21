package rescisao

import (
	"testing"
)

// TestExemploDoAnexo é o cenário 25 (trabalhista.md §10).
func TestExemploDoAnexo(t *testing.T) {
	ps := calcular(t, contrato(t, SemJustaCausa, AvisoIndenizado), exemplo(t))
	conferir(t, ps, map[string]string{
		RubricaAvisoPrevio: "3600.00", RubricaSaldoSalario: "1500.00", RubricaDecimoTerceiro: "1000.00",
		RubricaFeriasVencidas: "3000.00", RubricaFeriasProporcionais: "3000.00", RubricaTercoFerias: "2000.00",
		RubricaFGTSRescisorio: "488.00", RubricaMultaFGTS: "3395.20", RubricaMulta477: "", RubricaMulta467: "",
	})
	quantidades := map[string]string{RubricaAvisoPrevio: "36 dias", RubricaDecimoTerceiro: "4/12",
		RubricaFeriasProporcionais: "12/12", RubricaSaldoSalario: "15 dias", RubricaFeriasVencidas: "30 dias"}
	for _, p := range ps {
		if q, ok := quantidades[p.Rubrica]; ok && p.Quantidade != q {
			t.Errorf("%s: quantidade %q, quer %q", p.Rubrica, p.Quantidade, q)
		}
		if !p.Vencimento.Equal(data(t, "25/03/2025")) {
			t.Errorf("%s: vencimento %s, quer 25/03/2025", p.Rubrica, p.Vencimento.Format("02/01/2006"))
		}
	}
	natureza := map[string][3]bool{RubricaSaldoSalario: {true, true, true}, RubricaDecimoTerceiro: {true, true, true},
		RubricaAvisoPrevio: {false, false, true}, RubricaFeriasVencidas: {}, RubricaTercoFerias: {}, RubricaMultaFGTS: {}}
	for _, p := range ps {
		if n, ok := natureza[p.Rubrica]; ok && n != [3]bool{p.Salarial, p.Tributavel, p.IncideFGTS} {
			t.Errorf("%s: natureza %v, quer %v", p.Rubrica, [3]bool{p.Salarial, p.Tributavel, p.IncideFGTS}, n)
		}
		if p.Rubrica == RubricaDecimoTerceiro && p.Competencia != "2025-13" {
			t.Errorf("13º competência %q", p.Competencia)
		}
	}
}

func TestDiasDeAviso(t *testing.T) {
	casos := []struct {
		admissao, dispensa string
		quer               int
	}{
		{"02/05/2022", "15/03/2025", 36},
		{"02/05/2022", "01/05/2023", 30},
		{"02/05/2022", "02/05/2023", 33},
		{"10/01/2000", "10/01/2025", 90},
		{"10/01/2010", "09/01/2030", 87},
		{"10/01/2025", "10/01/2025", 30},
	}
	for _, c := range casos {
		if got := DiasDeAviso(data(t, c.admissao), data(t, c.dispensa)); got != c.quer {
			t.Errorf("%s → %s: %d, quer %d", c.admissao, c.dispensa, got, c.quer)
		}
	}
}
