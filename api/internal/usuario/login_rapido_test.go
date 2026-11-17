package usuario_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// montarRapido é o montar com o LOGIN_RAPIDO_EMAIL ligado (spec 058); padrao vazio deixa o login rápido desligado.
func montarRapido(t *testing.T, padrao func(*pgxpool.Pool) string) (*pgxpool.Pool, http.Handler, string) {
	t.Helper()
	pool := testebanco.Pool(t)
	email := padrao(pool)
	m := usuario.New(pool)
	m.UsarLoginRapido(email)
	mux := http.NewServeMux()
	for _, r := range m.Rotas() {
		mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	}
	return pool, mux, email
}

// entrarSoSenha manda o corpo sem o campo email, como a tela nova do login.
func entrarSoSenha(t *testing.T, h http.Handler, s string) *httptest.ResponseRecorder {
	t.Helper()
	resp := httptest.NewRecorder()
	corpo := `{"senha":"` + s + `"}`
	h.ServeHTTP(resp, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/sessao", bytes.NewReader([]byte(corpo))))
	return resp
}

func TestLoginRapido_SemEmailEntraComOPadrao(t *testing.T) {
	_, h, _ := montarRapido(t, func(p *pgxpool.Pool) string {
		email, _ := novoAdmin(t, p, "Escritório A")
		return "  " + strings.ToUpper(email) + " "
	})
	if resp := entrarSoSenha(t, h, senha); resp.Code != http.StatusOK {
		t.Fatalf("login sem e-mail = %d, quero 200", resp.Code)
	} else {
		cookieDe(t, resp)
	}
	if resp := entrar(t, h, "", senha); resp.Code != http.StatusOK {
		t.Errorf("login com e-mail vazio = %d, quero 200", resp.Code)
	}
	if resp := entrar(t, h, "   ", senha); resp.Code != http.StatusOK {
		t.Errorf("login com e-mail só de espaços = %d, quero 200", resp.Code)
	}
}

func TestLoginRapido_DesligadoDa401IgualCredencialErrada(t *testing.T) {
	pool, h, _ := montarRapido(t, func(*pgxpool.Pool) string { return "" })
	email, _ := novoAdmin(t, pool, "Escritório A")
	sem := entrarSoSenha(t, h, senha)
	errada := entrar(t, h, email, "senha-errada-123")
	if sem.Code != http.StatusUnauthorized || sem.Body.String() != errada.Body.String() {
		t.Errorf("sem e-mail e sem padrão = %d %q, quero 401 igual à senha errada %q", sem.Code, sem.Body.String(), errada.Body.String())
	}
	if len(sem.Result().Cookies()) != 0 {
		t.Error("login rápido desligado gravou cookie")
	}
}

func TestLoginRapido_EmailInformadoIgnoraOPadrao(t *testing.T) {
	pool, h, padrao := montarRapido(t, func(p *pgxpool.Pool) string {
		email, _ := novoAdmin(t, p, "Escritório A")
		return email
	})
	outro, tenantOutro := novoAdmin(t, pool, "Escritório B")
	resp := entrar(t, h, outro, senha)
	if resp.Code != http.StatusOK {
		t.Fatalf("login com outro e-mail = %d, quero 200", resp.Code)
	}
	var tenant string
	c := cookieDe(t, resp)
	err := pool.QueryRow(t.Context(), "SELECT tenant_id::text FROM sessoes WHERE token_hash = sha256($1::text::bytea)", c.Value).Scan(&tenant)
	if err != nil || tenant != tenantOutro.String() {
		t.Errorf("sessão no tenant %q (%v), quero o do e-mail informado %q", tenant, err, tenantOutro.String())
	}
	if errada := entrar(t, h, "ninguem@exemplo.invalid", senha); errada.Code != http.StatusUnauthorized {
		t.Errorf("e-mail informado inexistente = %d, quero 401 (não pode cair no padrão %s)", errada.Code, padrao)
	}
}

func TestLoginRapido_SextaFalhaBloqueiaOPadrao(t *testing.T) {
	_, h, padrao := montarRapido(t, func(p *pgxpool.Pool) string {
		email, _ := novoAdmin(t, p, "Escritório A")
		return email
	})
	for range 5 {
		if resp := entrarSoSenha(t, h, "senha-errada-123"); resp.Code != http.StatusUnauthorized {
			t.Fatalf("falha no login rápido = %d, quero 401", resp.Code)
		}
	}
	if resp := entrarSoSenha(t, h, senha); resp.Code != http.StatusTooManyRequests || resp.Header().Get("Retry-After") == "" {
		t.Errorf("6ª tentativa sem e-mail = %d, quero 429", resp.Code)
	}
	if resp := entrar(t, h, padrao, senha); resp.Code != http.StatusTooManyRequests {
		t.Errorf("6ª tentativa com o e-mail padrão = %d, quero 429: as falhas contam no e-mail padrão", resp.Code)
	}
}
