package recrutamento

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

// mensageiroFalso é a Meta na fronteira: guarda o que mandaria e falha quando pedido.
type mensageiroFalso struct {
	enviados []EnvioConvite
	falha    error
}

func (m *mensageiroFalso) ConferirTemplate(_ context.Context, _ pgtype.UUID, nome string) error {
	if nome != "convite_entrevista" {
		return ErrSemTemplate
	}
	return nil
}

func (m *mensageiroFalso) EnviarConvite(_ context.Context, e EnvioConvite) (string, error) {
	if m.falha != nil {
		return "", m.falha
	}
	m.enviados = append(m.enviados, e)
	return "wamid.1", nil
}

var agenda = map[string]string{"inicio": "2026-11-10T14:00:00-03:00", "fim": "2026-11-10T14:30:00-03:00", "linkReuniao": "https://meet.google.com/abc"}

func (c cenario) candidatoRegistrado(t *testing.T) string {
	t.Helper()
	w := c.chamar(t, "a-atendente", http.MethodPost, "/v1/candidatos", map[string]string{"nome": "Ana Souza", "vaga": "Estágio", "whatsapp": "75998765432"})
	if w.Code != http.StatusCreated {
		t.Fatalf("cadastrar: %d %s", w.Code, w.Body)
	}
	var cand struct{ ID string }
	_ = json.Unmarshal(w.Body.Bytes(), &cand)
	return cand.ID
}

func (c cenario) contar(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := c.pool.QueryRow(t.Context(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Cenário 14: só de registrado; status agendado e a tarefa do responsável com prazo no início, juntos.
func TestAgendarEntrevista(t *testing.T) {
	c := montar(t)
	id := c.candidatoRegistrado(t)
	if w := c.chamar(t, "", http.MethodPost, "/v1/candidatos/"+id+"/entrevistas", agenda); w.Code != http.StatusUnauthorized {
		t.Fatalf("sem sessão: %d", w.Code)
	}
	if w := c.chamar(t, "b-admin", http.MethodPost, "/v1/candidatos/"+id+"/entrevistas", agenda); w.Code != http.StatusNotFound {
		t.Fatalf("outro escritório: %d", w.Code)
	}
	ruim := map[string]string{"inicio": agenda["inicio"], "fim": agenda["fim"], "linkReuniao": "http://meet"}
	if w := c.chamar(t, "a-atendente", http.MethodPost, "/v1/candidatos/"+id+"/entrevistas", ruim); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("link sem https: %d", w.Code)
	}
	w := c.chamar(t, "a-atendente", http.MethodPost, "/v1/candidatos/"+id+"/entrevistas", agenda)
	if w.Code != http.StatusCreated {
		t.Fatalf("agendar: %d %s", w.Code, w.Body)
	}
	var e Entrevista
	_ = json.Unmarshal(w.Body.Bytes(), &e)
	if e.TarefaID == "" || e.InicioPorExtenso != "terça-feira, 10 de novembro de 2026, às 14h00" {
		t.Fatalf("entrevista = %+v", e)
	}
	if n := c.contar(t, `SELECT count(*) FROM tarefas t JOIN entrevistas e ON (e.tenant_id, e.tarefa_id) = (t.tenant_id, t.id)
		JOIN candidatos ca ON (ca.tenant_id, ca.id) = (e.tenant_id, e.candidato_id)
		WHERE e.id = $1 AND t.prazo = e.inicio AND t.responsavel_id IS NOT NULL AND ca.status = 'agendado'`, e.ID); n != 1 {
		t.Fatalf("tarefa com prazo no início e candidato agendado = %d", n)
	}
	if n := c.contar(t, `SELECT count(*) FROM eventos WHERE nome = 'entrevista.agendada.v1' AND dados->>'entrevistaId' = $1`, e.ID); n != 1 {
		t.Fatalf("evento = %d", n)
	}
	if w := c.chamar(t, "a-atendente", http.MethodPost, "/v1/candidatos/"+id+"/entrevistas", agenda); w.Code != http.StatusConflict {
		t.Fatalf("agendar de novo: %d", w.Code)
	}
	d := c.chamar(t, "a-atendente", http.MethodGet, "/v1/candidatos/"+id, nil)
	var det Detalhe
	_ = json.Unmarshal(d.Body.Bytes(), &det)
	if len(det.Entrevistas) != 1 || det.Entrevistas[0].ID != e.ID {
		t.Fatalf("detalhe sem a entrevista: %s", d.Body)
	}
}

func (c cenario) agendada(t *testing.T) (candidato, entrevista string) {
	t.Helper()
	candidato = c.candidatoRegistrado(t)
	w := c.chamar(t, "a-atendente", http.MethodPost, "/v1/candidatos/"+candidato+"/entrevistas", agenda)
	var e Entrevista
	_ = json.Unmarshal(w.Body.Bytes(), &e)
	return candidato, e.ID
}

func jobConvite(entrevista string, tenant pgtype.UUID, tentativa int) *river.Job[ConvidarArgs] {
	return &river.Job[ConvidarArgs]{
		JobRow: &rivertype.JobRow{Attempt: tentativa, MaxAttempts: tentativasConvite},
		Args:   ConvidarArgs{TenantID: tenant.String(), EntrevistaID: entrevista},
	}
}

// Cenários 15 e 16: template aprovado com nome, data por extenso e link; sem template, 409; clicar de novo não reenvia.
func TestConvidarEntrevista(t *testing.T) {
	c := montar(t)
	m := &mensageiroFalso{}
	c.s.LigarMensageiro(m)
	_, ent := c.agendada(t)
	url := "/v1/entrevistas/" + ent + "/convite"
	if w := c.chamar(t, "", http.MethodPost, url, map[string]string{"template": "convite_entrevista"}); w.Code != http.StatusUnauthorized {
		t.Fatalf("sem sessão: %d", w.Code)
	}
	if w := c.chamar(t, "b-admin", http.MethodPost, url, map[string]string{"template": "convite_entrevista"}); w.Code != http.StatusNotFound {
		t.Fatalf("outro escritório: %d", w.Code)
	}
	if w := c.chamar(t, "a-atendente", http.MethodPost, url, map[string]string{"template": "outro"}); w.Code != http.StatusConflict {
		t.Fatalf("sem template: %d", w.Code)
	}
	for range 2 {
		if w := c.chamar(t, "a-atendente", http.MethodPost, url, map[string]string{"template": "convite_entrevista"}); w.Code != http.StatusAccepted {
			t.Fatalf("convidar: %d %s", w.Code, w.Body)
		}
	}
	if n := c.contar(t, `SELECT count(*) FROM river_job WHERE kind = 'recrutamento.convidar_entrevista' AND args->>'entrevista_id' = $1`, ent); n != 1 {
		t.Fatalf("jobs = %d, quero 1", n)
	}
	tenant := c.tenantDa(t, ent)
	w := NovoConvidador(c.s)
	for range 2 { // o job repetido não manda duas vezes
		if err := w.Work(t.Context(), jobConvite(ent, tenant, 1)); err != nil {
			t.Fatal(err)
		}
	}
	if len(m.enviados) != 1 {
		t.Fatalf("enviados = %d", len(m.enviados))
	}
	e := m.enviados[0]
	if e.Whatsapp != "+5575998765432" || e.Valores != [3]string{"Ana Souza", "terça-feira, 10 de novembro de 2026, às 14h00", "https://meet.google.com/abc"} {
		t.Fatalf("envio = %+v", e)
	}
	if n := c.contar(t, `SELECT count(*) FROM convites_entrevista WHERE entrevista_id = $1 AND situacao = 'enviado' AND mensagem_id_meta = 'wamid.1'`, ent); n != 1 {
		t.Fatalf("convite enviado = %d", n)
	}
}

// Cenário 17: Meta fora ou credencial inválida tenta de novo; na última tentativa fica falhou com o motivo.
func TestConviteFalhaComMotivo(t *testing.T) {
	c := montar(t)
	m := &mensageiroFalso{}
	c.s.LigarMensageiro(m)
	_, ent := c.agendada(t)
	if w := c.chamar(t, "a-atendente", http.MethodPost, "/v1/entrevistas/"+ent+"/convite", map[string]string{"template": "convite_entrevista"}); w.Code != http.StatusAccepted {
		t.Fatalf("convidar: %d", w.Code)
	}
	tenant := c.tenantDa(t, ent)
	m.falha = &RecusaError{Motivo: "Canal sem credencial da Meta; avise o administrador"}
	w := NovoConvidador(c.s)
	if err := w.Work(t.Context(), jobConvite(ent, tenant, 1)); !errors.As(err, new(*RecusaError)) {
		t.Fatalf("primeira tentativa devolve o erro para o River tentar de novo: %v", err)
	}
	if err := w.Work(t.Context(), jobConvite(ent, tenant, tentativasConvite)); err != nil {
		t.Fatal(err)
	}
	if n := c.contar(t, `SELECT count(*) FROM convites_entrevista WHERE entrevista_id = $1 AND situacao = 'falhou'
		AND motivo = 'Canal sem credencial da Meta; avise o administrador'`, ent); n != 1 {
		t.Fatalf("convite falhou = %d", n)
	}
	// Pedir de novo reabre o que falhou e põe outro job; o envio sai e o motivo some.
	m.falha = nil
	if w := c.chamar(t, "a-atendente", http.MethodPost, "/v1/entrevistas/"+ent+"/convite", map[string]string{"template": "convite_entrevista"}); w.Code != http.StatusAccepted {
		t.Fatalf("convidar de novo: %d", w.Code)
	}
	if n := c.contar(t, `SELECT count(*) FROM river_job WHERE kind = 'recrutamento.convidar_entrevista' AND args->>'entrevista_id' = $1`, ent); n != 2 {
		t.Fatalf("jobs = %d, quero 2", n)
	}
	if err := w.Work(t.Context(), jobConvite(ent, tenant, 1)); err != nil {
		t.Fatal(err)
	}
	if n := c.contar(t, `SELECT count(*) FROM convites_entrevista WHERE entrevista_id = $1 AND situacao = 'enviado' AND motivo IS NULL`, ent); n != 1 || len(m.enviados) != 1 {
		t.Fatalf("reenvio: enviado = %d, mensagens = %d", n, len(m.enviados))
	}
}

func (c cenario) tenantDa(t *testing.T, entrevista string) pgtype.UUID {
	t.Helper()
	var tenant pgtype.UUID
	if err := c.pool.QueryRow(t.Context(), `SELECT tenant_id FROM entrevistas WHERE id = $1`, entrevista).Scan(&tenant); err != nil {
		t.Fatal(err)
	}
	return tenant
}
