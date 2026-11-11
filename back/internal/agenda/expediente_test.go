package agenda

import (
	"testing"
	"time"
)

// Spec 051, Agente integrado: fora do horário de atendimento o agente não marca.
func TestRegra_Cabe(t *testing.T) {
	r, err := regraDe(configPadrao())
	if err != nil {
		t.Fatal(err)
	}
	sp, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	quinta := func(h, m int) time.Time { return time.Date(2026, 11, 5, h, m, 0, 0, sp) }
	casos := []struct {
		nome string
		t    time.Time
		dur  int
		quer bool
	}{
		{"10h no expediente", quinta(10, 0), 30, true},
		{"3h da manhã", quinta(3, 0), 30, false},
		{"passa do fechamento", quinta(16, 45), 30, false},
		{"pega a pausa", quinta(11, 45), 30, false},
		{"depois da pausa", quinta(13, 0), 60, true},
		{"sábado", time.Date(2026, 11, 7, 10, 0, 0, 0, sp), 30, false},
	}
	for _, c := range casos {
		if got := r.cabe(c.t, c.dur); got != c.quer {
			t.Errorf("%s: cabe = %v, quero %v", c.nome, got, c.quer)
		}
	}
}
