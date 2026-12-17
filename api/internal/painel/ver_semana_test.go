package painel

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Spec 088, critérios 4, 5 e 6: a semana de 12 a 18/10/2026 vista na quarta 14/10 às 15h de São Paulo.
var agoraSemana = time.Date(2026, 10, 14, 15, 0, 0, 0, fusoSP)

// semearSemana põe no tenant e audiências, tarefas, lembrete, pastas, comprovantes e uma parcela paga na semana;
// devolve o admin do tenant.
func semearSemana(t *testing.T, m mesa, e string) sessao.Identidade {
	t.Helper()
	at := m.sessoes[e]
	admin := inserir(t, m.pool, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@teste.local', 'Bia Rocha', 'admin', 'x') RETURNING id`, at.TenantID)
	urgente := inserir(t, m.pool, `INSERT INTO clientes (tenant_id, nome, urgencia) VALUES ($1, 'Fernando', 'urgente') RETURNING id`,
		at.TenantID)
	inserir(t, m.pool, `INSERT INTO itens_barema (tenant_id, cliente_id, modelo_nome, rotulo, ordem) VALUES ($1, $2, 'Base', 'RG', 1)
		RETURNING id`, at.TenantID, urgente)
	feita := inserir(t, m.pool, `INSERT INTO clientes (tenant_id, nome, status) VALUES ($1, 'Carla', 'concluido') RETURNING id`, at.TenantID)
	inserir(t, m.pool, `INSERT INTO clientes_eventos (tenant_id, cliente_id, tipo, para, criado_em)
		VALUES ($1, $2, 'status', 'concluido', '2026-10-13 11:00-03') RETURNING id`, at.TenantID, feita)
	for _, a := range [][2]string{{"2026-10-12 09:00-03", "agendada"}, {"2026-10-15 10:00-03", "agendada"},
		{"2026-10-14 08:00-03", "realizada"}, {"2026-10-19 09:00-03", "agendada"}} {
		inserir(t, m.pool, `INSERT INTO audiencias (tenant_id, cliente_id, tipo, data_hora, status, criado_por)
			VALUES ($1, $2, 'conciliacao', $3::timestamptz, $4, $5) RETURNING id`, at.TenantID, urgente, a[0], a[1], admin)
	}
	tarefa := func(resp pgtype.UUID, prazo, status string) {
		inserir(t, m.pool, `INSERT INTO tarefas (tenant_id, descricao, responsavel_id, prazo, status, origem, concluida_por, concluida_em)
			VALUES ($1, 'Habeas corpus', $2::uuid, $3::timestamptz, $4::text, 'pessoa',
			        CASE WHEN $4::text = 'concluida' THEN $2::uuid END, CASE WHEN $4::text = 'concluida' THEN $3::timestamptz END)
			RETURNING id`, at.TenantID, resp, prazo, status)
	}
	tarefa(at.UsuarioID, "2026-10-13 10:00-03", "pendente")  // atrasada
	tarefa(at.UsuarioID, "2026-10-14 18:00-03", "pendente")  // hoje
	tarefa(at.UsuarioID, "2026-10-14 09:00-03", "concluida") // concluída hoje
	tarefa(admin, "2026-10-14 20:00-03", "pendente")         // do admin, hoje
	inserir(t, m.pool, `INSERT INTO lembretes (tenant_id, para_usuario_id, criado_por, mensagem) VALUES ($1, $2, $3, 'Ligar')
		RETURNING id`, at.TenantID, at.UsuarioID, admin)
	semearFinanceiro(t, m, e) // na semana, só o comprovante novo de quarta (1000)
	inserir(t, m.pool, `INSERT INTO parcelas_honorario (tenant_id, honorario_id, numero, valor_centavos, vencimento, situacao, pago_em)
		SELECT $1, id, 9, 30000, '2026-10-13', 'paga', now() FROM honorarios WHERE tenant_id = $1 RETURNING id`, at.TenantID)
	return sessao.Identidade{TenantID: at.TenantID, UsuarioID: admin, Papel: sessao.Admin}
}

func TestVerSemana_Atendente(t *testing.T) {
	m := novaMesa(t)
	semearSemana(t, m, "a")
	semearSemana(t, m, "b")
	s, err := VerSemana(t.Context(), m.pool, m.sessoes["a"], agoraSemana)
	if err != nil {
		t.Fatal(err)
	}
	if s.Inicio != "2026-10-12" || s.Fim != "2026-10-18" || s.Hoje != "2026-10-14" {
		t.Errorf("semana = %s..%s hoje %s", s.Inicio, s.Fim, s.Hoje)
	}
	conferirAudienciasSemana(t, s.Audiencias)
	conferirFazerDoAtendente(t, s.Fazer)
	conferirPastasSemana(t, s.Pastas)
	conferirFinanceiroDoAtendente(t, s.Financeiro)
}

func conferirAudienciasSemana(t *testing.T, a AudienciasSemana) {
	t.Helper()
	aud := make([]int64, 0, 7)
	prazos := make([]int64, 0, 7)
	for _, d := range a.PorDia {
		aud, prazos = append(aud, d.Audiencias), append(prazos, d.Prazos)
	}
	if a.Total != 2 || !slices.Equal(aud, []int64{1, 0, 0, 1, 0, 0, 0}) ||
		!slices.Equal(prazos, []int64{0, 1, 1, 0, 0, 0, 0}) || a.PorDia[6].Dia != "2026-10-18" {
		t.Errorf("audiências = %+v", a)
	}
	if len(a.Proximas) != 1 || a.Proximas[0].Titulo != "Fernando" {
		t.Errorf("próximas = %+v", a.Proximas)
	}
}

func conferirFazerDoAtendente(t *testing.T, f FazerHoje) {
	t.Helper()
	if f.Hoje != 1 || f.Atrasadas != 1 || f.Fatais != 2 || f.ConcluidasHoje != 1 || f.Lembretes != 1 {
		t.Errorf("fazer = %+v", f)
	}
	if len(f.Tarefas) != 2 || !f.Tarefas[0].Atrasada || f.Tarefas[1].Atrasada || f.Tarefas[0].ResponsavelNome != "Ana Lima" {
		t.Errorf("tarefas = %+v", f.Tarefas)
	}
}

func conferirPastasSemana(t *testing.T, p PastasSemana) {
	t.Helper()
	if p.PendentesDocumento != 1 || p.PrecisamAtencao != 1 || p.FinalizadasSemana != 1 || len(p.PorStatus) != 6 ||
		p.PorStatus[0] != (PastasDoStatus{"falta_documento", 1}) || p.PorStatus[4] != (PastasDoStatus{"concluido", 1}) {
		t.Errorf("pastas = %+v", p)
	}
}

func conferirFinanceiroDoAtendente(t *testing.T, fin FinanceiroSemana) {
	t.Helper()
	if fin.Comprovantes != 1 || fin.AConfirmar != 1 || fin.Confirmados != 0 ||
		!slices.Equal(fin.ComprovantesPorDia, []int64{0, 0, 1, 0, 0, 0, 0}) {
		t.Errorf("comprovantes = %+v", fin)
	}
	if fin.ClientesAPagar != 1 || fin.ParcelasNaSemana != 2 || fin.ParcelasPagas != 1 || fin.Atrasadas != 1 {
		t.Errorf("parcelas = %+v", fin)
	}
	if fin.ComprovantesCentavos != nil || fin.AReceberCentavos != nil {
		t.Error("centavos para atendente")
	}
}

func TestVerSemana_Admin(t *testing.T) {
	m := novaMesa(t)
	admin := semearSemana(t, m, "a")
	semearSemana(t, m, "b")
	s, err := VerSemana(t.Context(), m.pool, admin, agoraSemana)
	if err != nil {
		t.Fatal(err)
	}
	if f := s.Fazer; f.Hoje != 2 || f.Atrasadas != 1 || f.Fatais != 3 || f.Lembretes != 0 || len(f.Tarefas) != 3 ||
		s.Audiencias.PorDia[2].Prazos != 2 {
		t.Errorf("admin vê todas as tarefas do tenant: %+v", s.Fazer)
	}
	fin := s.Financeiro
	// no tenant b os valores são mil vezes maiores: entrar algo de lá muda a soma
	if fin.ComprovantesCentavos == nil || *fin.ComprovantesCentavos != 1000 || fin.AReceberCentavos == nil ||
		*fin.AReceberCentavos != 20000 {
		t.Errorf("centavos do admin = %v %v", fin.ComprovantesCentavos, fin.AReceberCentavos)
	}
}

func TestSemanaHTTP(t *testing.T) {
	m := novaMesa(t)
	for _, c := range []struct {
		token string
		quero int
	}{{"", http.StatusUnauthorized}, {"a", http.StatusOK}} {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/painel/semana", nil)
		if c.token != "" {
			r.Header.Set("Cookie", sessao.NomeCookie+"="+c.token)
		}
		w := httptest.NewRecorder()
		m.h.ServeHTTP(w, r)
		if w.Code != c.quero {
			t.Fatalf("%q = %d, quero %d", c.token, w.Code, c.quero)
		}
		if c.token == "" {
			continue
		}
		var v map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil || strings.Contains(w.Body.String(), "Centavos") {
			t.Errorf("corpo = %s", w.Body.String())
		}
	}
}
