package painel

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 049-C, cenários 14 a 17: admin cria, atendente não, só o destinatário muda, destinatário inválido dá 422.

type mesaLembretes struct {
	pool    *pgxpool.Pool
	sessoes sessoesFalsas
	inativo pgtype.UUID
	h       http.Handler
}

// novaMesaLembretes cria o escritório a (admin, atendente, colega e um inativo) e o b (um atendente).
func novaMesaLembretes(t *testing.T) mesaLembretes {
	t.Helper()
	pool := testebanco.Pool(t)
	m := mesaLembretes{pool: pool, sessoes: sessoesFalsas{}}
	usuario := func(tenant pgtype.UUID, nome, papel string, ativo bool) pgtype.UUID {
		return inserir(t, pool, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash, ativo)
			VALUES ($1, uuidv7()::text || '@teste.local', $2, $3, 'x', $4) RETURNING id`, tenant, nome, papel, ativo)
	}
	a := inserir(t, pool, `INSERT INTO tenants (nome) VALUES ('A') RETURNING id`)
	b := inserir(t, pool, `INSERT INTO tenants (nome) VALUES ('B') RETURNING id`)
	m.sessoes["admin"] = sessao.Identidade{TenantID: a, UsuarioID: usuario(a, "Rita Admin", "admin", true), Papel: sessao.Admin}
	m.sessoes["ana"] = sessao.Identidade{TenantID: a, UsuarioID: usuario(a, "Ana", "atendente", true), Papel: sessao.Atendente}
	m.sessoes["beto"] = sessao.Identidade{TenantID: a, UsuarioID: usuario(a, "Beto", "atendente", true), Papel: sessao.Atendente}
	m.sessoes["outro"] = sessao.Identidade{TenantID: b, UsuarioID: usuario(b, "Outro", "admin", true), Papel: sessao.Admin}
	m.inativo = usuario(a, "Saiu", "atendente", false)
	m.h = servidor.New(pool, "teste", RotasLembretes(m.sessoes, pool)...)
	return m
}

func (m mesaLembretes) pedir(t *testing.T, quem, metodo, caminho, corpo string, cab ...string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
	if quem != "" {
		req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: quem, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	}
	for i := 0; i+1 < len(cab); i += 2 {
		req.Header.Set(cab[i], cab[i+1])
	}
	rec := httptest.NewRecorder()
	m.h.ServeHTTP(rec, req)
	return rec
}

func corpoCriar(para pgtype.UUID, msg string) string {
	b, _ := json.Marshal(map[string]string{"paraUsuarioId": para.String(), "mensagem": msg})
	return string(b)
}

func (m mesaLembretes) contar(t *testing.T) int {
	t.Helper()
	var n int
	if err := m.pool.QueryRow(t.Context(), `SELECT count(*) FROM lembretes WHERE tenant_id = $1`,
		m.sessoes["admin"].TenantID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestLembretes_AdminCriaEDestinatarioVeEMuda(t *testing.T) {
	m := novaMesaLembretes(t)
	chave := "0192f0a4-0000-7000-8000-0000000000aa"
	var criado Lembrete
	for range 2 {
		rec := m.pedir(t, "admin", http.MethodPost, "/v1/lembretes", corpoCriar(m.sessoes["ana"].UsuarioID, "Ligar"), "Idempotency-Key", chave)
		if rec.Code != http.StatusCreated {
			t.Fatalf("criar = %d %s", rec.Code, rec.Body)
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &criado); err != nil {
			t.Fatal(err)
		}
	}
	if n := m.contar(t); n != 1 {
		t.Fatalf("Idempotency-Key repetida gravou %d", n)
	}
	if criado.Status != Pendente {
		t.Errorf("criado = %+v", criado)
	}
	var meus []Lembrete
	rec := m.pedir(t, "ana", http.MethodGet, "/v1/lembretes", "")
	if err := json.Unmarshal(rec.Body.Bytes(), &meus); err != nil || len(meus) != 1 || meus[0].CriadoPor != "Rita Admin" {
		t.Fatalf("lista da Ana = %d %s", rec.Code, rec.Body)
	}
	conferirMudarStatus(t, m, "/v1/lembretes/"+criado.ID.String()+"/status")
	if rec := m.pedir(t, "outro", http.MethodGet, "/v1/lembretes", ""); rec.Body.String() != "[]\n" {
		t.Errorf("outro tenant viu: %s", rec.Body)
	}
}

// conferirMudarStatus: colega e outro tenant dão 404; a Ana conclui e reabre.
func conferirMudarStatus(t *testing.T, m mesaLembretes, caminho string) {
	t.Helper()
	for _, quem := range []string{"beto", "outro"} {
		if rec := m.pedir(t, quem, http.MethodPatch, caminho, `{"status":"concluido"}`); rec.Code != http.StatusNotFound {
			t.Errorf("%s mudou o lembrete da Ana: %d", quem, rec.Code)
		}
	}
	rec := m.pedir(t, "ana", http.MethodPatch, caminho, `{"status":"concluido"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"concluidoEm"`) {
		t.Fatalf("concluir = %d %s", rec.Code, rec.Body)
	}
	rec = m.pedir(t, "ana", http.MethodPatch, caminho, `{"status":"pendente"}`)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), `"concluidoEm"`) {
		t.Fatalf("reabrir = %d %s", rec.Code, rec.Body)
	}
}

func TestLembretes_RecusasSemGravar(t *testing.T) {
	m := novaMesaLembretes(t)
	ana := m.sessoes["ana"].UsuarioID
	casos := []struct {
		nome, quem, corpo string
		codigo            int
	}{
		{"sem sessão", "", corpoCriar(ana, "x"), http.StatusUnauthorized},
		{"atendente", "beto", corpoCriar(ana, "x"), http.StatusForbidden},
		{"mensagem vazia", "admin", corpoCriar(ana, ""), http.StatusUnprocessableEntity},
		{"mensagem longa", "admin", corpoCriar(ana, strings.Repeat("é", 501)), http.StatusUnprocessableEntity},
		{"inativo", "admin", corpoCriar(m.inativo, "x"), http.StatusUnprocessableEntity},
		{"outro tenant", "admin", corpoCriar(m.sessoes["outro"].UsuarioID, "x"), http.StatusUnprocessableEntity},
	}
	for _, c := range casos {
		if rec := m.pedir(t, c.quem, http.MethodPost, "/v1/lembretes", c.corpo); rec.Code != c.codigo {
			t.Errorf("%s = %d, quer %d (%s)", c.nome, rec.Code, c.codigo, rec.Body)
		}
	}
	if rec := m.pedir(t, "", http.MethodGet, "/v1/lembretes", ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("GET sem sessão = %d", rec.Code)
	}
	if n := m.contar(t); n != 0 {
		t.Errorf("recusas gravaram %d", n)
	}
}
