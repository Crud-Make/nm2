package processo

import (
	"testing"
	"time"
)

func diaISO(s string) time.Time {
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return d
}

// Spec 026, cenário 8: tabela de casos do cálculo da data limite.
func TestDataLimite(t *testing.T) {
	casos := []struct {
		nome      string
		intimacao string
		dias      int
		corrido   bool
		quero     string
	}{
		{"úteis pulam fim de semana e Finados", "2026-10-28", 5, false, "2026-11-05"},
		{"15 úteis", "2026-10-28", 15, false, "2026-11-19"},
		{"intimação na sexta começa na segunda", "2026-10-23", 1, false, "2026-10-26"},
		{"Carnaval não conta", "2026-02-13", 2, false, "2026-02-19"},
		{"Sexta-feira Santa não conta", "2026-04-01", 2, false, "2026-04-06"},
		{"Corpus Christi não conta", "2026-06-03", 1, false, "2026-06-05"},
		{"Consciência Negra não conta", "2026-11-19", 1, false, "2026-11-23"},
		{"Natal não conta", "2026-12-24", 1, false, "2026-12-28"},
		{"Carnaval de 2027 pela Páscoa", "2027-02-05", 1, false, "2027-02-10"},
		{"corrido que vence no sábado vai à segunda", "2026-10-20", 4, true, "2026-10-26"},
		{"corrido que vence em feriado vai ao próximo útil", "2026-10-28", 5, true, "2026-11-03"},
		{"corrido em dia útil fica", "2026-10-19", 3, true, "2026-10-22"},
	}
	for _, c := range casos {
		got := DataLimite(diaISO(c.intimacao), c.dias, c.corrido)
		if !got.Equal(diaISO(c.quero)) {
			t.Errorf("%s: %s + %d = %s, quero %s", c.nome, c.intimacao, c.dias, got.Format(time.DateOnly), c.quero)
		}
	}
}

func TestPascoa(t *testing.T) {
	for ano, quero := range map[int]string{2024: "2024-03-31", 2025: "2025-04-20", 2026: "2026-04-05", 2027: "2027-03-28"} {
		if got := pascoa(ano); !got.Equal(diaISO(quero)) {
			t.Errorf("Páscoa de %d = %s, quero %s", ano, got.Format(time.DateOnly), quero)
		}
	}
}

func TestHojeSP_NoiteEmSaoPauloAindaEOMesmoDia(t *testing.T) {
	agora := time.Date(2026, 10, 29, 2, 0, 0, 0, time.UTC) // 23h do dia 28 em São Paulo
	if got := HojeSP(agora); !got.Equal(diaISO("2026-10-28")) {
		t.Errorf("HojeSP = %s, quero 2026-10-28", got.Format(time.DateOnly))
	}
}

func TestDiasUteisAte(t *testing.T) {
	if n := diasUteisAte(diaISO("2026-10-28"), diaISO("2026-11-03")); n != 3 {
		t.Errorf("de 28/10 a 03/11 = %d dias úteis, quero 3 (Finados no meio)", n)
	}
	if n := diasUteisAte(diaISO("2026-10-28"), diaISO("2026-10-28")); n != 0 {
		t.Errorf("no dia = %d, quero 0", n)
	}
}
