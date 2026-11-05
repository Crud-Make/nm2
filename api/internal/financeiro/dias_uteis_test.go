package financeiro

import (
	"testing"
	"time"
)

func TestFaltaPorDiaUtil(t *testing.T) {
	d := func(s string) time.Time { v, _ := time.Parse(time.DateOnly, s); return v }
	nov := periodoDe(Mensal, d("2026-11-01")) // 30/11 é segunda
	for _, c := range []struct {
		nome  string
		falta int64
		hoje  string
		quero int64 // -1 = nulo
	}{
		{"item 21: 420000 em 9 dias úteis", 420000, "2026-11-18", 46667},
		{"exato não arredonda", 900, "2026-11-30", 900},
		{"período que já passou é nulo", 100, "2026-12-31", -1},
		{"falta zero", 0, "2026-11-19", 0},
		{"período futuro conta do início", 2100, "2026-10-15", 100},
	} {
		got := faltaPorDiaUtil(c.falta, nov, d(c.hoje))
		if (c.quero == -1) != (got == nil) || (got != nil && *got != c.quero) {
			t.Errorf("%s: got %v, quero %d", c.nome, got, c.quero)
		}
	}
}

func TestDiasUteis(t *testing.T) {
	d := func(s string) time.Time { v, _ := time.Parse(time.DateOnly, s); return v }
	if n := diasUteis(d("2026-11-18"), d("2026-11-30")); n != 9 {
		t.Errorf("18 a 30/11 = %d dias úteis, quero 9", n)
	}
	if n := diasUteis(d("2026-11-21"), d("2026-11-22")); n != 0 {
		t.Errorf("sábado e domingo = %d, quero 0", n)
	}
}
