package usuario_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// Spec 097, critério 5: a pessoa escolhe ou tira o próprio avatar; fora da lista 422, corpo quebrado ou campo extra
// 400, sem sessão 401 e um escritório nunca mexe no avatar do outro.

func montarComConfig(t *testing.T) (*pgxpool.Pool, http.Handler) {
	t.Helper()
	pool, _ := montar(t)
	m := usuario.New(pool)
	mux := http.NewServeMux()
	for _, r := range append(m.Rotas(), m.RotasConfiguracoes(nil)...) {
		mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	}
	return pool, mux
}

func putAvatar(t *testing.T, h http.Handler, c *http.Cookie, corpo string) int {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/v1/eu/avatar", strings.NewReader(corpo))
	if c != nil {
		req.AddCookie(c)
	}
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, req)
	return resp.Code
}

func avatarDoEu(t *testing.T, h http.Handler, c *http.Cookie) (string, bool) {
	t.Helper()
	var eu map[string]any
	if err := json.Unmarshal(pedir(t, h, http.MethodGet, "/v1/eu", c).Body.Bytes(), &eu); err != nil {
		t.Fatal(err)
	}
	a, ok := eu["avatar"].(string)
	return a, ok
}

func TestAvatar_EscolheTiraERecusa(t *testing.T) {
	pool, h := montarComConfig(t)
	emailA, tenantA := novoAdmin(t, pool, "Escritório A")
	atendente := "atendente-" + tenantA.String() + "@exemplo.invalid"
	if err := usuario.Criar(t.Context(), pool, tenantA, usuario.Novo{Email: atendente, Nome: "Bia", Papel: sessao.Atendente, Senha: senha}); err != nil {
		t.Fatal(err)
	}
	admin, bia := cookieDe(t, entrar(t, h, emailA, senha)), cookieDe(t, entrar(t, h, atendente, senha))
	if code := putAvatar(t, h, admin, `{"avatar":"avatar-03"}`); code != http.StatusNoContent {
		t.Fatalf("admin escolhe = %d", code)
	}
	if code := putAvatar(t, h, bia, `{"avatar":"avatar-12"}`); code != http.StatusNoContent {
		t.Fatalf("atendente escolhe = %d", code)
	}
	if a, _ := avatarDoEu(t, h, admin); a != "avatar-03" {
		t.Fatalf("eu.avatar do admin = %q", a)
	}
	casos := map[string]int{
		`{"avatar":"avatar-13"}`: http.StatusUnprocessableEntity, `{"avatar":"avatar-00"}`: http.StatusUnprocessableEntity,
		`{"avatar":"gato"}`: http.StatusUnprocessableEntity, `{"avatar":5}`: http.StatusBadRequest, `{}`: http.StatusBadRequest,
		`{"avatar":"avatar-01","foto":"x"}`: http.StatusBadRequest, `{"avatar":`: http.StatusBadRequest,
		`[]`: http.StatusBadRequest, strings.Repeat(" ", 300): http.StatusRequestEntityTooLarge,
	}
	for corpo, quero := range casos {
		if code := putAvatar(t, h, admin, corpo); code != quero {
			t.Errorf("%.40q = %d, quero %d", corpo, code, quero)
		}
	}
	if a, _ := avatarDoEu(t, h, admin); a != "avatar-03" {
		t.Fatalf("recusa mudou o avatar para %q", a)
	}
	if code := putAvatar(t, h, admin, `{"avatar":null}`); code != http.StatusNoContent {
		t.Fatalf("tirar = %d", code)
	}
	if a, ok := avatarDoEu(t, h, admin); ok {
		t.Fatalf("avatar tirado ainda vem: %q", a)
	}
	if a, _ := avatarDoEu(t, h, bia); a != "avatar-12" {
		t.Fatalf("tirar o do admin mexeu na Bia: %q", a)
	}
	if code := putAvatar(t, h, nil, `{"avatar":"avatar-01"}`); code != http.StatusUnauthorized {
		t.Fatalf("sem sessão = %d", code)
	}
}

func TestAvatar_IsoladoPorEscritorio(t *testing.T) {
	pool, h := montarComConfig(t)
	emailA, tenantA := novoAdmin(t, pool, "Escritório A")
	emailB, tenantB := novoAdmin(t, pool, "Escritório B")
	a, b := cookieDe(t, entrar(t, h, emailA, senha)), cookieDe(t, entrar(t, h, emailB, senha))
	if putAvatar(t, h, a, `{"avatar":"avatar-02"}`) != http.StatusNoContent || putAvatar(t, h, b, `{"avatar":"avatar-09"}`) != http.StatusNoContent {
		t.Fatal("escolher falhou")
	}
	var deA, deB string
	q := `SELECT avatar FROM usuarios WHERE tenant_id = $1`
	if err := pool.QueryRow(t.Context(), q, tenantA).Scan(&deA); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(t.Context(), q, tenantB).Scan(&deB); err != nil {
		t.Fatal(err)
	}
	if deA != "avatar-02" || deB != "avatar-09" {
		t.Fatalf("A = %q, B = %q", deA, deB)
	}
	if av, _ := avatarDoEu(t, h, b); av != "avatar-09" {
		t.Fatalf("B vê %q", av)
	}
}
