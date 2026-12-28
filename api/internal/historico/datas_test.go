package historico

import (
	"testing"
	"time"
)

func ptr(s string) *string { return &s }

func TestLerDataExemplosReais(t *testing.T) {
	casos := []struct {
		texto string
		quer  time.Time
	}{
		{"04/07/2026 04:00 AM (America/Sao_Paulo)", time.Date(2026, 4, 7, 4, 0, 0, 0, saoPaulo)},
		{"10/18/2025 04:00 AM (America/Sao_Paulo)", time.Date(2025, 10, 18, 4, 0, 0, 0, saoPaulo)},
		{"02/23/2026 11:45 PM (America/Sao_Paulo)", time.Date(2026, 2, 23, 23, 45, 0, 0, saoPaulo)},
		{"01/19/2026 12:15 PM (America/Sao_Paulo)", time.Date(2026, 1, 19, 12, 15, 0, 0, saoPaulo)},
		{"01/19/2026 12:15 AM (America/Sao_Paulo)", time.Date(2026, 1, 19, 0, 15, 0, 0, saoPaulo)},
	}
	for _, c := range casos {
		got := lerData(ptr(c.texto))
		if got == nil || !got.Equal(c.quer) {
			t.Errorf("%q: got %v, quer %v", c.texto, got, c.quer)
		}
	}
	abril := lerData(ptr("04/07/2026 04:00 AM (America/Sao_Paulo)"))
	if abril.Month() != time.April || abril.Day() != 7 {
		t.Errorf("04/07 tem de ser 7 de abril, veio %v", abril)
	}
	if _, off := abril.Zone(); off != -3*3600 {
		t.Errorf("offset %d, quer -03:00", off)
	}
}

func TestLerDataForaDoLayout(t *testing.T) {
	for _, s := range []string{
		"02/30/2026 04:00 AM (America/Sao_Paulo)", naoRetornado, "", "04/07/2026 04:00 AM",
		"2026-04-07", "04/07/2026 04:00 AM (UTC)", "4/7/2026 4:00 AM (America/Sao_Paulo)",
	} {
		if got := lerData(ptr(s)); got != nil {
			t.Errorf("%q deveria ficar sem data, veio %v", s, got)
		}
	}
	if lerData(nil) != nil {
		t.Error("nulo vira data")
	}
	if situacaoData(nil) != situacaoNulo || situacaoData(ptr(naoRetornado)) != situacaoNaoData ||
		situacaoData(ptr("01/19/2026 12:15 PM (America/Sao_Paulo)")) != situacaoValido {
		t.Error("situação da data errada")
	}
}
