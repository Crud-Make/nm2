package calendario

import (
	"testing"
	"time"
)

func dia(s string) time.Time {
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return d
}

// B7: Páscoa por Meeus/Jones/Butcher.
func TestPascoa(t *testing.T) {
	for ano, quero := range map[int]string{2019: "2019-04-21", 2024: "2024-03-31", 2025: "2025-04-20", 2026: "2026-04-05", 2027: "2027-03-28"} {
		if got := Pascoa(ano); !got.Equal(dia(quero)) {
			t.Errorf("Páscoa de %d = %s, quero %s", ano, got.Format(time.DateOnly), quero)
		}
	}
}

// B7-B11: cada origem de dia sem expediente, ligada e desligada.
func TestSemExpediente(t *testing.T) {
	todos := Opcoes{Forenses: true, Suspensao: true}
	so := Opcoes{}
	local := Opcoes{Locais: map[time.Time]string{dia("2026-03-19"): "São José (comarca)", dia("2026-11-20"): "Feriado municipal"}}
	casos := []struct {
		nome   string
		o      Opcoes
		d      string
		sem    bool
		origem Origem
	}{
		{"B7 Carnaval segunda 2026", so, "2026-02-16", true, Nacional},
		{"B7 Carnaval terça 2026", so, "2026-02-17", true, Nacional},
		{"B7 Cinzas é forense", so, "2026-02-18", false, ""},
		{"B7 Cinzas com forenses", todos, "2026-02-18", true, Forense},
		{"B7 Sexta-feira Santa 2026", so, "2026-04-03", true, Nacional},
		{"B7 Corpus Christi 2026", so, "2026-06-04", true, Nacional},
		{"B8 Consciência Negra", so, "2026-11-20", true, Nacional},
		{"B8 Tiradentes", so, "2026-04-21", true, Nacional},
		{"B9 Dia do Advogado desligado", so, "2026-08-11", false, ""},
		{"B9 Dia do Advogado ligado", todos, "2026-08-11", true, Forense},
		{"B9 Servidor Público ligado", todos, "2026-10-28", true, Forense},
		{"B10 suspensão 20/12", todos, "2026-12-21", true, Suspensao},
		{"B10 suspensão 20/01", todos, "2027-01-20", true, Suspensao},
		{"B10 21/01 já conta", todos, "2027-01-21", false, ""},
		{"B10 suspensão desligada", so, "2026-12-22", false, ""},
		{"B11 local em dia útil", local, "2026-03-19", true, Local},
		{"B11 local sobrepõe nacional", local, "2026-11-20", true, Local},
		{"fim de semana sem feriado", so, "2026-03-21", true, ""},
		{"dia útil comum", todos, "2026-03-18", false, ""},
	}
	for _, c := range casos {
		f, sem := c.o.SemExpediente(dia(c.d))
		if sem != c.sem || f.Origem != c.origem {
			t.Errorf("%s: sem=%v origem=%q, quero sem=%v origem=%q", c.nome, sem, f.Origem, c.sem, c.origem)
		}
	}
}

// A spec 026 conta só nacional: forense e suspensão não entram em FeriadoNacional.
func TestFeriadoNacionalSoNacional(t *testing.T) {
	for d, quero := range map[string]bool{"2026-02-16": true, "2026-06-04": true, "2026-02-18": false, "2026-08-11": false, "2026-12-22": false} {
		if got := FeriadoNacional(dia(d)); got != quero {
			t.Errorf("%s: %v, quero %v", d, got, quero)
		}
	}
}
