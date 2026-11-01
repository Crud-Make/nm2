package bi

import (
	"net/http"
	"slices"
	"testing"
)

// Spec 039-A pelas rotas: movimento, sem resposta, semanas, 422, 401 e tenant.

func TestSemanaDoInstante_DomingoNoiteFicaNaSemana(t *testing.T) {
	casos := map[string]string{
		"2026-11-01 21:30": "2026-10-26", // domingo depois das 21 h: em UTC já é segunda (defeito 3)
		"2026-11-01 23:59": "2026-10-26",
		"2026-11-02 00:00": "2026-11-02",
		"2026-10-29 10:00": "2026-10-26",
	}
	for instante, quero := range casos {
		if got := semanaDoInstante(quando(instante).UTC()).Data(); got != quero {
			t.Errorf("%s: semana %s, quero %s", instante, got, quero)
		}
	}
}

func TestSemanaQueNaoESegunda422(t *testing.T) {
	m := novaMesa(t)
	for _, inicio := range []string{"2026-10-27", "26/10/2026", ""} {
		if st := m.pedir(t, "a", http.MethodGet, "/v1/bi/semana?inicio="+inicio, "", nil); st != http.StatusUnprocessableEntity {
			t.Errorf("GET inicio=%q = %d, quero 422", inicio, st)
		}
		if st := m.pedir(t, "a", http.MethodPost, "/v1/bi/semana/leitura", `{"inicio":"`+inicio+`"}`, nil); st != http.StatusUnprocessableEntity {
			t.Errorf("POST inicio=%q = %d, quero 422", inicio, st)
		}
	}
}

func TestBI_401(t *testing.T) {
	m := novaMesa(t)
	for _, r := range [][2]string{{"GET", "/v1/bi/semanas"}, {"GET", "/v1/bi/semana?inicio=2026-10-26"}, {"POST", "/v1/bi/semana/leitura"}} {
		if st := m.pedir(t, "", r[0], r[1], `{"inicio":"2026-10-26"}`, nil); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d, quero 401", r[0], r[1], st)
		}
	}
}

// Itens 3 e 7, com a virada de domingo às 21 h e o escritório B no mesmo banco.
func TestRelatorio_MovimentoESemRespostaComTenant(t *testing.T) {
	m := novaMesa(t)
	ana := m.conversa(t, "a", "Ana", "2026-10-27 09:00")
	m.mensagem(t, "a", ana, "cliente", "2026-10-27 09:00")
	m.mensagem(t, "a", ana, "ia", "2026-10-27 09:01")
	m.mensagem(t, "a", ana, "cliente", "2026-11-01 21:30") // domingo à noite: semana de 26/10, sem resposta
	bia := m.conversa(t, "a", "Bia", "2026-10-20 09:00")
	m.mensagem(t, "a", bia, "cliente", "2026-10-21 09:00") // semana anterior
	m.mensagem(t, "a", bia, "cliente", "2026-10-28 09:00")
	m.mensagem(t, "a", bia, "humano", "2026-10-28 10:00")
	outro := m.conversa(t, "b", "Carlos", "2026-10-27 09:00")
	m.mensagem(t, "b", outro, "cliente", "2026-10-27 09:00")

	var rel Relatorio
	if st := m.pedir(t, "a", http.MethodGet, "/v1/bi/semana?inicio=2026-10-26", "", &rel); st != http.StatusOK {
		t.Fatalf("GET = %d", st)
	}
	quero := Movimento{ContatosNovos: 1, ContatosNovosAntes: 1, Recebidas: 3, RecebidasAntes: 1, Enviadas: 2, ConversasAtivas: 2}
	if rel.Movimento != quero {
		t.Errorf("movimento = %+v, quero %+v", rel.Movimento, quero)
	}
	if len(rel.Atencao.SemResposta) != 1 || rel.Atencao.SemResposta[0].Nome != "Ana" || rel.Atencao.SemResposta[0].ConversaID != ana.String() {
		t.Errorf("sem resposta = %+v, quero só a Ana", rel.Atencao.SemResposta)
	}
	if rel.Inicio != "2026-10-26" || rel.Fim != "2026-11-01" {
		t.Errorf("semana = %s a %s", rel.Inicio, rel.Fim)
	}
}

func TestSemRespostaContaIAEHumano(t *testing.T) {
	m := novaMesa(t)
	for nome, autor := range map[string]string{"pela IA": "ia", "por pessoa": "humano"} {
		c := m.conversa(t, "a", nome, "2026-10-27 09:00")
		m.mensagem(t, "a", c, "cliente", "2026-10-27 09:00")
		m.mensagem(t, "a", c, autor, "2026-10-27 09:05")
	}
	var rel Relatorio
	m.pedir(t, "a", http.MethodGet, "/v1/bi/semana?inicio=2026-10-26", "", &rel)
	if len(rel.Atencao.SemResposta) != 0 {
		t.Errorf("sem resposta = %+v, quero vazio: a IA e a pessoa responderam", rel.Atencao.SemResposta)
	}
}

func TestBlocoNaoMigradoVemNull(t *testing.T) {
	m := novaMesa(t)
	var bruto map[string]any
	if st := m.pedir(t, "a", http.MethodGet, "/v1/bi/semana?inicio=2026-10-26", "", &bruto); st != http.StatusOK {
		t.Fatalf("GET = %d", st)
	}
	for _, campo := range []string{"funil", "fatos", "fatosTotal", "respostasConfiaveisDesde"} {
		if v, ok := bruto[campo]; !ok || v != nil {
			t.Errorf("%s = %v (presente %v), quero null", campo, v, ok)
		}
	}
	atencao := bruto["atencao"].(map[string]any)
	for _, campo := range []string{"reclamaram", "pagamentoAtrasado", "duvidaAberta"} {
		if v, ok := atencao[campo]; !ok || v != nil {
			t.Errorf("atencao.%s = %v, quero null", campo, v)
		}
	}
	if s, ok := atencao["semResposta"].([]any); !ok || len(s) != 0 {
		t.Errorf("semResposta = %v, quero lista vazia (primeira execução)", atencao["semResposta"])
	}
}

func TestSemanas_AtualEntraEOutroTenantNao(t *testing.T) {
	m := novaMesa(t)
	c := m.conversa(t, "a", "Ana", "2026-10-01 09:00")
	m.mensagem(t, "a", c, "cliente", "2026-10-13 09:00")
	m.mensagem(t, "a", c, "ia", "2026-10-18 21:30") // domingo à noite: semana de 12/10
	b := m.conversa(t, "b", "Carlos", "2026-10-01 09:00")
	m.mensagem(t, "b", b, "cliente", "2026-10-20 09:00")

	var semanas []SemanaNoSeletor
	if st := m.pedir(t, "a", http.MethodGet, "/v1/bi/semanas", "", &semanas); st != http.StatusOK {
		t.Fatalf("GET = %d", st)
	}
	quero := []SemanaNoSeletor{{Semana: "2026-10-26"}, {Semana: "2026-10-12", Mensagens: 2}}
	if !slices.Equal(semanas, quero) {
		t.Errorf("semanas = %+v, quero %+v", semanas, quero)
	}
}
