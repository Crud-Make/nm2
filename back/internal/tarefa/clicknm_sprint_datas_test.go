package tarefa

import (
	"testing"
	"time"
)

func TestDatasDasSprints(t *testing.T) {
	d := func(s string) time.Time { v, _ := time.Parse(time.DateOnly, s); return v }
	casos := []struct {
		nome        string
		r           RegraSprint
		hoje        string
		inicio, fim string
		seguinteIni string
		seguinteFim string
	}{
		// 07/11/2026 é sábado
		{"1 semana, segunda", RegraSprint{DuracaoSemanas: 1, DiaInicio: time.Monday}, "2026-11-07", "2026-11-09", "2026-11-15", "2026-11-16", "2026-11-22"},
		{"2 semanas, sábado (hoje)", RegraSprint{DuracaoSemanas: 2, DiaInicio: time.Saturday}, "2026-11-07", "2026-11-07", "2026-11-20", "2026-11-21", "2026-12-04"},
		{"4 semanas, domingo", RegraSprint{DuracaoSemanas: 4, DiaInicio: time.Sunday}, "2026-11-07", "2026-11-08", "2026-12-05", "2026-12-06", "2027-01-02"},
		// fim domingo 15/11 (feriado) -> sexta 13/11; a seguinte começa na segunda 16/11, fim 22/11 -> sexta 20/11 é feriado -> 19/11
		{"pular não úteis", RegraSprint{DuracaoSemanas: 1, DiaInicio: time.Monday, PularNaoUteis: true}, "2026-11-07", "2026-11-09", "2026-11-13", "2026-11-16", "2026-11-19"},
	}
	for _, c := range casos {
		i, f := DatasPrimeiraSprint(c.r, d(c.hoje))
		si, sf := DatasSprintSeguinte(c.r, f)
		got := []string{i.Format(time.DateOnly), f.Format(time.DateOnly), si.Format(time.DateOnly), sf.Format(time.DateOnly)}
		want := []string{c.inicio, c.fim, c.seguinteIni, c.seguinteFim}
		for k := range got {
			if got[k] != want[k] {
				t.Errorf("%s: %v, quer %v", c.nome, got, want)
				break
			}
		}
	}
	if n := NomeSprint(modeloSprintPadrao, 3, d("2026-11-09"), d("2026-11-15")); n != "Sprint 3 (09/11 – 15/11)" {
		t.Errorf("nome: %q", n)
	}
}
