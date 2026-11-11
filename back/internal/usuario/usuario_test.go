package usuario_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/usuario"
)

const senha = "senha-certa-123"

func montar(t *testing.T) (*pgxpool.Pool, http.Handler) {
	t.Helper()
	pool := testebanco.Pool(t)
	mux := http.NewServeMux()
	for _, r := range usuario.New(pool).Rotas() {
		mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	}
	return pool, mux
}

// novoAdmin cria um escritório com o nome dado e devolve o e-mail do admin.
func novoAdmin(t *testing.T, pool *pgxpool.Pool, escritorio string) (string, pgtype.UUID) {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), "SELECT uuidv7()").Scan(&id); err != nil {
		t.Fatal(err)
	}
	email := "admin-" + id.String() + "@exemplo.invalid"
	tenantID, err := usuario.CriarAdmin(t.Context(), pool, escritorio, usuario.Novo{Email: email, Nome: "Ana", Senha: senha})
	if err != nil {
		t.Fatal(err)
	}
	return email, tenantID
}

func entrar(t *testing.T, h http.Handler, email, s string) *httptest.ResponseRecorder {
	t.Helper()
	corpo, _ := json.Marshal(map[string]string{"email": email, "senha": s}) // map de string sempre serializa
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/sessao", bytes.NewReader(corpo)))
	return resp
}

func cookieDe(t *testing.T, resp *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range resp.Result().Cookies() {
		if c.Name == sessao.NomeCookie {
			return c
		}
	}
	t.Fatalf("resposta %d sem cookie de sessão", resp.Code)
	return nil
}

func pedir(t *testing.T, h http.Handler, metodo, caminho string, c *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), metodo, caminho, nil)
	req.AddCookie(c)
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, req)
	return resp
}
