package usuario_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// A direção troca as áreas de alguém do escritório; quem não é admin leva 403, sem sessão 401, outro escritório 404.
func TestTrocarAreas(t *testing.T) {
	pool, h := montar(t)
	cookieA, tenantA := adminLogado(t, pool, h, "A")
	cookieB, _ := adminLogado(t, pool, h, "B")
	email := "areas-" + tenantA.String() + "@exemplo.invalid"
	if err := usuario.Criar(t.Context(), pool, tenantA, usuario.Novo{Email: email, Nome: "X", Papel: sessao.Atendente, Senha: senha}); err != nil {
		t.Fatal(err)
	}
	var id string
	if err := pool.QueryRow(t.Context(), "SELECT id::text FROM usuarios WHERE email = $1", email).Scan(&id); err != nil {
		t.Fatal(err)
	}
	patch := func(c *http.Cookie, corpo string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPatch, "/v1/usuarios/"+id, strings.NewReader(corpo))
		if c != nil {
			req.AddCookie(c)
		}
		resp := httptest.NewRecorder()
		h.ServeHTTP(resp, req)
		return resp
	}
	if r := patch(cookieA, `{"areas":["juridico"]}`); r.Code != http.StatusOK {
		t.Fatalf("admin = %d %s", r.Code, r.Body)
	}
	if r := patch(cookieA, `{"areas":["ti"]}`); r.Code != http.StatusBadRequest {
		t.Errorf("área fora da lista = %d, quero 400", r.Code)
	}
	if r := patch(nil, `{"areas":[]}`); r.Code != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", r.Code)
	}
	if r := patch(cookieDe(t, entrar(t, h, email, senha)), `{"areas":[]}`); r.Code != http.StatusForbidden {
		t.Errorf("atendente = %d, quero 403", r.Code)
	}
	if r := patch(cookieB, `{"areas":[]}`); r.Code != http.StatusNotFound {
		t.Errorf("outro escritório = %d, quero 404", r.Code)
	}
	var eu struct {
		Areas []string `json:"areas"`
	}
	_ = json.Unmarshal(pedir(t, h, http.MethodGet, "/v1/eu", cookieDe(t, entrar(t, h, email, senha))).Body.Bytes(), &eu)
	if len(eu.Areas) != 1 || eu.Areas[0] != "juridico" {
		t.Errorf("eu.areas = %v, quero [juridico]", eu.Areas)
	}
}
