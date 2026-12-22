package painel

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"
)

// Spec 097, critérios 3 e 4: o mês corrente em São Paulo (dia 1 ao último dia), foto e avatar na linha do ranking e
// período fora da lista 422.

func TestPeriodoDoRanking_SemanaMesEInvalido(t *testing.T) {
	casos := []struct{ agora, periodo, inicio, fim string }{
		{"2026-12-31T23:30:00-03:00", PeriodoMes, "2026-12-01", "2026-12-31"}, // já janeiro em UTC
		{"2027-02-10T12:00:00-03:00", PeriodoMes, "2027-02-01", "2027-02-28"},
		{"2028-02-29T00:05:00-03:00", PeriodoMes, "2028-02-01", "2028-02-29"},
		{"2026-12-27T23:59:00-03:00", "", "2026-12-21", "2026-12-27"},
		{"2026-12-28T00:00:00-03:00", PeriodoSemana, "2026-12-28", "2027-01-03"},
	}
	for _, c := range casos {
		agora, _ := time.Parse(time.RFC3339, c.agora)
		ini, fim, err := periodoDoRanking(agora.UTC(), c.periodo)
		if err != nil || ini.Format(time.DateOnly) != c.inicio || fim.AddDate(0, 0, -1).Format(time.DateOnly) != c.fim {
			t.Errorf("%s %q = %s a %s (%v)", c.agora, c.periodo, ini, fim, err)
		}
		if !fim.After(ini) || ini.Location() != fusoSP {
			t.Errorf("%s: intervalo fora de São Paulo %s %s", c.agora, ini, fim)
		}
	}
	if _, _, err := periodoDoRanking(time.Now(), "ano"); !errors.Is(err, ErrPeriodoInvalido) {
		t.Fatalf("periodo ano = %v", err)
	}
}

func TestRanking_MesComBordasFotoEAvatar(t *testing.T) {
	m := novaMesaInformes(t)
	ana, beto := m.sessoes["ana"].UsuarioID, m.sessoes["beto"].UsuarioID
	m.tarefaConcluida(t, ana, "2026-12-01T00:10:00-03:00")  // dia 1 em SP: entra
	m.tarefaConcluida(t, ana, "2026-11-30T23:50:00-03:00")  // novembro em SP (já dezembro em UTC): fora
	m.tarefaConcluida(t, ana, "2026-12-31T23:50:00-03:00")  // último dia em SP (já janeiro em UTC): entra
	m.tarefaConcluida(t, beto, "2027-01-01T00:10:00-03:00") // janeiro: fora
	m.peca(t, beto, "peticao", "finalizado", "2026-12-02T10:00:00-03:00")
	foto := inserir(t, m.pool, `UPDATE usuarios SET foto_midia = uuidv7() WHERE id = $1 RETURNING foto_midia`, ana)
	inserir(t, m.pool, `UPDATE usuarios SET avatar = 'avatar-07' WHERE id = $1 RETURNING id`, beto)
	for _, agora := range []string{"2026-12-01T00:00:00-03:00", "2026-12-31T23:59:00-03:00"} {
		instante, _ := time.Parse(time.RFC3339, agora)
		r, err := VerRanking(t.Context(), m.pool, m.sessoes["admin"], instante.UTC(), PeriodoMes)
		if err != nil || r.Inicio != "2026-12-01" || r.Fim != "2026-12-31" || len(r.Pessoas) != 2 {
			t.Fatalf("%s: %+v %v", agora, r, err)
		}
		a, b := r.Pessoas[0], r.Pessoas[1]
		if a.UsuarioID != ana || a.TarefasConcluidas != 2 || a.Avatar != "" ||
			a.FotoURL != "/v1/usuarios/"+ana.String()+"/foto?v="+foto.String() {
			t.Fatalf("%s: Ana = %+v", agora, a)
		}
		if b.UsuarioID != beto || b.Total != 1 || b.PecasFinalizadas != 1 || b.Avatar != "avatar-07" || b.FotoURL != "" {
			t.Fatalf("%s: Beto = %+v", agora, b)
		}
	}
}

func TestRanking_RotaComPeriodo(t *testing.T) {
	m := novaMesaInformes(t)
	m.tarefaConcluida(t, m.sessoes["ana"].UsuarioID, time.Now().Format(time.RFC3339))
	for _, q := range []string{"", "?periodo=semana", "?periodo=mes"} {
		rec := m.pedir(t, "beto", http.MethodGet, "/v1/painel/ranking-semana"+q, "")
		var r RankingDaSemana
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &r) != nil || len(r.Pessoas) != 1 || r.Pessoas[0].Nome != "Ana" {
			t.Fatalf("%q = %d %s", q, rec.Code, rec.Body)
		}
		if q == "?periodo=mes" && r.Inicio[8:] != "01" {
			t.Fatalf("mês começa em %s", r.Inicio)
		}
	}
	if rec := m.pedir(t, "beto", http.MethodGet, "/v1/painel/ranking-semana?periodo=ano", ""); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("periodo=ano = %d %s", rec.Code, rec.Body)
	}
}
