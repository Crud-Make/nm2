package painel

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Spec 049-B: audiências, prazo fatal 48 h, parados e produtividade só para admin, avisos, 401 e tenant.

// às 23h de São Paulo de 15/10/2026 (02h UTC de 16/10) o hoje ainda é 15/10.
var agoraJuridico = time.Date(2026, 10, 15, 23, 0, 0, 0, fusoSP)

// semearJuridico põe no tenant da sessão e um admin, tarefas, audiências, um processo parado e um aviso aberto.
func semearJuridico(t *testing.T, m mesa, e string) sessao.Identidade {
	t.Helper()
	at := m.sessoes[e]
	admin := inserir(t, m.pool, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@teste.local', 'Bia Rocha', 'admin', 'x') RETURNING id`, at.TenantID)
	tarefa := func(resp pgtype.UUID, prazo, status string) {
		inserir(t, m.pool, `INSERT INTO tarefas (tenant_id, descricao, responsavel_id, prazo, status, origem, concluida_por, concluida_em)
			VALUES ($1, 'Contestação', $2, $3::timestamptz, $4, 'pessoa',
			        CASE WHEN $4 = 'concluida' THEN $2 END, CASE WHEN $4 = 'concluida' THEN $3::timestamptz END) RETURNING id`,
			at.TenantID, resp, prazo, status)
	}
	tarefa(at.UsuarioID, "2026-10-14 10:00-03", "pendente")  // vencida, minha
	tarefa(at.UsuarioID, "2026-10-17 22:00-03", "pendente")  // em 47 h, minha
	tarefa(at.UsuarioID, "2026-10-18 00:00-03", "pendente")  // passa de 48 h
	tarefa(admin, "2026-10-16 10:00-03", "em_andamento")     // do admin
	tarefa(at.UsuarioID, "2026-10-05 10:00-03", "concluida") // concluída no mês
	cliente := inserir(t, m.pool, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Cliente') RETURNING id`, at.TenantID)
	for _, a := range [][2]string{{"2026-10-15 09:00-03", "agendada"}, {"2026-10-20 14:00-03", "agendada"},
		{"2026-10-02 14:00-03", "realizada"}, {"2026-10-16 00:30-03", "agendada"}} {
		inserir(t, m.pool, `INSERT INTO audiencias (tenant_id, cliente_id, tipo, data_hora, status, criado_por)
			VALUES ($1, $2, 'conciliacao', $3::timestamptz, $4, $5) RETURNING id`, at.TenantID, cliente, a[0], a[1], admin)
	}
	inserir(t, m.pool, `INSERT INTO processos (tenant_id, numero_cnj, criado_em) VALUES ($1, '00000011220268260100', '2026-09-01') RETURNING id`, at.TenantID)
	inserir(t, m.pool, `INSERT INTO processos (tenant_id, numero_cnj) VALUES ($1, '00000022220268260100') RETURNING id`, at.TenantID)
	return sessao.Identidade{TenantID: at.TenantID, UsuarioID: admin, Papel: sessao.Admin}
}

func TestVerJuridico_Atendente(t *testing.T) {
	m := novaMesa(t)
	semearJuridico(t, m, "a")
	semearJuridico(t, m, "b")
	p, err := VerJuridico(t.Context(), m.pool, m.nomes, m.sessoes["a"], agoraJuridico)
	if err != nil {
		t.Fatal(err)
	}
	if p.Saudacao != "Boa noite, Ana" {
		t.Errorf("saudação = %q", p.Saudacao)
	}
	if len(p.PrazosFatais) != 2 || !p.PrazosFatais[0].Vencido || p.PrazosFatais[1].Vencido || p.PrazosFatais[0].Responsavel != "" {
		t.Errorf("prazos = %+v (só as minhas, vencida e em 48 h, sem responsável)", p.PrazosFatais)
	}
	if len(p.AudienciasHoje) != 1 || p.ProximaAudiencia == nil || p.ProximaAudiencia.DiasQueFaltam != 1 ||
		p.ProximaAudiencia.Titulo != "Conciliação" {
		t.Errorf("hoje = %+v próxima = %+v", p.AudienciasHoje, p.ProximaAudiencia)
	}
	if p.ProcessosParados != nil || p.Escritorio != nil || p.Produtividade.Ranking != nil {
		t.Error("campo de admin calculado para atendente")
	}
	conferirTarefasDoAtendente(t, p, m.sessoes["a"].UsuarioID.String())
}

func TestVerJuridico_Admin(t *testing.T) {
	m := novaMesa(t)
	admin := semearJuridico(t, m, "a")
	semearJuridico(t, m, "b")
	p, err := VerJuridico(t.Context(), m.pool, m.nomes, admin, agoraJuridico)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.PrazosFatais) != 3 {
		t.Errorf("admin vê %d prazos, quero 3 (todos do tenant)", len(p.PrazosFatais))
	}
	if pp := p.ProcessosParados; pp == nil || pp.Total != 1 || pp.Lista[0].DiasParado != 44 {
		t.Errorf("parados = %+v", pp)
	}
	if pr := p.Produtividade; pr.AudienciasRealizadas != 1 || len(pr.PorPessoa) != 1 || len(pr.Ranking) != 2 ||
		pr.Ranking[0] != (LinhaDoRanking{Nome: "Ana Lima", Concluidas: 1, Total: 4}) {
		t.Errorf("produtividade = %+v", pr)
	}
	if e := p.Escritorio; e == nil || e.ProcessosParados != 1 || e.AudienciasHoje != 1 || e.TopColaborador == nil {
		t.Errorf("escritório = %+v", e)
	}
}

func TestPainelJuridico_Rota(t *testing.T) {
	m := novaMesa(t)
	for _, e := range []string{"a", "b", "b"} {
		inserir(t, m.pool, `INSERT INTO avisos (tenant_id, tipo, gravidade, titulo, corpo)
			VALUES ($1, 'teste', 'atencao', 'Aviso', 'Corpo') RETURNING id`, m.sessoes[e].TenantID)
	}
	for _, c := range []struct {
		token string
		quero int
	}{{"", http.StatusUnauthorized}, {"a", http.StatusOK}} {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/painel/juridico", nil)
		if c.token != "" {
			r.Header.Set("Cookie", sessao.NomeCookie+"="+c.token)
		}
		w := httptest.NewRecorder()
		m.h.ServeHTTP(w, r)
		if w.Code != c.quero {
			t.Fatalf("%q = %d, quero %d", c.token, w.Code, c.quero)
		}
		if c.quero != http.StatusOK {
			continue
		}
		var p map[string]any
		if err := json.NewDecoder(w.Body).Decode(&p); err != nil {
			t.Fatal(err)
		}
		if p["avisosAbertos"] != 1.0 || strings.Contains(w.Body.String(), "processosParados") {
			t.Errorf("corpo = %s (aviso de outro tenant ou campo de admin)", w.Body.String())
		}
	}
}

// conferirTarefasDoAtendente: só a minha linha da produtividade, os 3 cartões e os 14 dias (PainelJuridico.tsx).
func conferirTarefasDoAtendente(t *testing.T, p Juridico, eu string) {
	t.Helper()
	if pr := p.Produtividade; len(pr.PorPessoa) != 1 || pr.PorPessoa[0].UsuarioID != eu ||
		pr.PorPessoa[0].TarefasConcluidas != 1 || pr.AudienciasRealizadas != 1 {
		t.Errorf("produtividade = %+v, quero só a minha linha", pr)
	}
	if p.Contadores != (Contadores{Finalizadas: 1, Pendentes: 3, PrazoFatal: 2}) || len(p.MinhasPendentes) != 3 || len(p.Tarefas) != 4 {
		t.Errorf("contadores = %+v pendentes %d lista %d", p.Contadores, len(p.MinhasPendentes), len(p.Tarefas))
	}
	if d := p.PrazosDuasSemanas; len(d) != 14 || d[0].Data != "2026-10-15" || d[2] != (DiaDePrazos{Data: "2026-10-17", Fatais: 1}) ||
		d[3].Comuns != 1 {
		t.Errorf("14 dias = %+v", d)
	}
}
