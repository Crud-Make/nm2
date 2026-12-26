package painel

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// Spec 095, critério 4: ranking da semana (segunda a domingo em São Paulo), ordem pelo total e nome, quem não fez nada
// ou saiu fica fora, outro escritório não entra.

func (m mesaLembretes) tarefaConcluida(t *testing.T, por pgtype.UUID, em string) {
	t.Helper()
	inserir(t, m.pool, `INSERT INTO tarefas (tenant_id, descricao, origem, status, concluida_por, concluida_em)
		SELECT tenant_id, 'feita', 'pessoa', 'concluida', id, $2::timestamptz FROM usuarios WHERE id = $1 RETURNING id`, por, em)
}

func (m mesaLembretes) peca(t *testing.T, autor pgtype.UUID, tipo, status, em string) {
	t.Helper()
	inserir(t, m.pool, `INSERT INTO documentos_producao (tenant_id, tipo, nome, conteudo, status, autor_id, atualizado_em,
		protocolada_em)
		SELECT tenant_id, $2, 'peça', 'x', $3, id, $4::timestamptz, CASE WHEN $3 = 'protocolada' THEN $4::timestamptz END
		FROM usuarios WHERE id = $1 RETURNING id`, autor, tipo, status, em)
}

func TestRanking_SemanaFusoOrdemEQuemFicaFora(t *testing.T) {
	m := novaMesaInformes(t)
	rita, ana, beto := m.sessoes["admin"].UsuarioID, m.sessoes["ana"].UsuarioID, m.sessoes["beto"].UsuarioID
	m.tarefaConcluida(t, ana, "2026-12-21T00:30:00-03:00") // segunda 00h30 em SP: entra
	m.tarefaConcluida(t, ana, "2026-12-20T23:30:00-03:00") // domingo anterior (já dia 21 em UTC): fora
	m.peca(t, ana, "peticao", "finalizado", "2026-12-27T23:00:00-03:00")
	m.peca(t, ana, "peticao", "finalizado", "2026-12-28T00:10:00-03:00") // próxima semana
	m.tarefaConcluida(t, beto, "2026-12-22T10:00:00-03:00")
	m.tarefaConcluida(t, beto, "2026-12-23T10:00:00-03:00")
	m.peca(t, beto, "peticao", "rascunho", "2026-12-23T10:00:00-03:00")
	m.peca(t, beto, "documento", "finalizado", "2026-12-23T10:00:00-03:00")
	for range 2 {
		m.peca(t, rita, "peticao", "finalizado", "2026-12-24T10:00:00-03:00")
	}
	m.peca(t, rita, "peticao", "protocolada", "2026-12-24T11:00:00-03:00")
	for range 5 {
		m.tarefaConcluida(t, m.inativo, "2026-12-22T10:00:00-03:00")
		m.tarefaConcluida(t, m.sessoes["outro"].UsuarioID, "2026-12-22T10:00:00-03:00")
	}
	quero := []PessoaDoRanking{
		{UsuarioID: rita, Nome: "Rita Admin", PecasFinalizadas: 3, Total: 3},
		{UsuarioID: ana, Nome: "Ana", TarefasConcluidas: 1, PecasFinalizadas: 1, Total: 2},
		{UsuarioID: beto, Nome: "Beto", TarefasConcluidas: 2, Total: 2},
	}
	for _, agora := range []string{"2026-12-21T00:00:00-03:00", "2026-12-23T12:00:00-03:00", "2026-12-27T23:59:00-03:00"} {
		instante, _ := time.Parse(time.RFC3339, agora)
		r, err := VerRanking(t.Context(), m.pool, m.sessoes["ana"], instante.UTC(), PeriodoSemana)
		if err != nil {
			t.Fatal(err)
		}
		if r.Inicio != "2026-12-21" || r.Fim != "2026-12-27" || len(r.Pessoas) != len(quero) {
			t.Fatalf("%s: %+v", agora, r)
		}
		for k := range quero {
			if r.Pessoas[k] != quero[k] {
				t.Fatalf("%s: linha %d = %+v, quero %+v", agora, k, r.Pessoas[k], quero[k])
			}
		}
	}
	r, err := VerRanking(t.Context(), m.pool, m.sessoes["outro"], time.Date(2026, 12, 23, 15, 0, 0, 0, time.UTC), "")
	if err != nil || len(r.Pessoas) != 1 || r.Pessoas[0].Nome != "Outro" {
		t.Fatalf("outro escritório: %+v %v", r, err)
	}
}

func TestRanking_RotaParaAtendenteESemanaVazia(t *testing.T) {
	m := novaMesaInformes(t)
	rec := m.pedir(t, "ana", http.MethodGet, "/v1/painel/ranking-semana", "")
	var r RankingDaSemana
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &r) != nil || r.Pessoas == nil || len(r.Pessoas) != 0 {
		t.Fatalf("atendente = %d %s", rec.Code, rec.Body)
	}
	if rec := m.pedir(t, "", http.MethodGet, "/v1/painel/ranking-semana", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem sessão = %d", rec.Code)
	}
}
