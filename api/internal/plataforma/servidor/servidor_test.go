package servidor

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type bancoFalso struct{ err error }

func (b bancoFalso) Ping(context.Context) error { return b.err }

func pedir(t *testing.T, h http.Handler, rota string) *httptest.ResponseRecorder {
	t.Helper()
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, httptest.NewRequestWithContext(t.Context(), http.MethodGet, rota, nil))
	return resp
}

func TestSaude(t *testing.T) {
	casos := []struct {
		nome   string
		banco  error
		rota   string
		status int
	}{
		{"healthz não depende do banco", errors.New("fora"), "/healthz", http.StatusOK},
		{"readyz com banco no ar", nil, "/readyz", http.StatusOK},
		{"readyz com banco fora", errors.New("fora"), "/readyz", http.StatusServiceUnavailable},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			resp := pedir(t, Novo(bancoFalso{c.banco}, "dev"), c.rota)
			if resp.Code != c.status {
				t.Fatalf("%s: esperava %d, veio %d", c.rota, c.status, resp.Code)
			}
		})
	}
}

func TestVersao(t *testing.T) {
	resp := pedir(t, Novo(bancoFalso{}, "abc123"), "/version")
	if resp.Body.String() != "abc123" {
		t.Fatalf("esperava a versão abc123, veio %q", resp.Body.String())
	}
}
