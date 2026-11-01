package financeiro

import (
	"slices"
	"testing"
	"time"
)

func TestDivideParcelas(t *testing.T) {
	casos := []struct {
		total int64
		n     int
		quero []int64
	}{
		{100000, 3, []int64{33333, 33333, 33334}},
		{100000, 1, []int64{100000}},
		{1000, 4, []int64{250, 250, 250, 250}},
		{5, 5, []int64{1, 1, 1, 1, 1}},
		{7, 3, []int64{2, 2, 3}},
		{999999999999, 120, nil},
	}
	for _, c := range casos {
		got := dividirParcelas(c.total, c.n)
		var soma int64
		for _, v := range got {
			soma += v
			if v <= 0 {
				t.Errorf("%d em %d: parcela %d não positiva", c.total, c.n, v)
			}
		}
		if soma != c.total || len(got) != c.n {
			t.Errorf("%d em %d: soma %d em %d parcelas", c.total, c.n, soma, len(got))
		}
		if c.quero != nil && !slices.Equal(got, c.quero) {
			t.Errorf("%d em %d = %v, quero %v", c.total, c.n, got, c.quero)
		}
	}
}

func TestVencimentoNoFimDoMes(t *testing.T) {
	data := func(s string) time.Time {
		d, err := time.Parse(time.DateOnly, s)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	casos := []struct {
		primeiro string
		n        int
		quero    []string
	}{
		{"2027-01-31", 3, []string{"2027-01-31", "2027-02-28", "2027-03-31"}},
		{"2028-01-31", 2, []string{"2028-01-31", "2028-02-29"}},
		{"2028-02-29", 3, []string{"2028-02-29", "2028-03-29", "2028-04-29"}},
		{"2026-11-30", 4, []string{"2026-11-30", "2026-12-30", "2027-01-30", "2027-02-28"}},
		{"2026-12-15", 2, []string{"2026-12-15", "2027-01-15"}},
	}
	for _, c := range casos {
		var got []string
		for _, d := range vencimentos(data(c.primeiro), c.n) {
			got = append(got, d.Format(time.DateOnly))
		}
		if !slices.Equal(got, c.quero) {
			t.Errorf("%s x %d = %v, quero %v", c.primeiro, c.n, got, c.quero)
		}
	}
}

func TestHojeSP(t *testing.T) {
	// 01:00 UTC de 02/01 ainda é 01/01 em São Paulo.
	agora := time.Date(2027, 1, 2, 1, 0, 0, 0, time.UTC)
	if got := hojeSP(agora).Format(time.DateOnly); got != "2027-01-01" {
		t.Errorf("hojeSP = %s, quero 2027-01-01", got)
	}
}
