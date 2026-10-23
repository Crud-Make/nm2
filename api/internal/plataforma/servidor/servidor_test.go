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
			resp := pedir(t, New(bancoFalso{c.banco}, "dev"), c.rota)
			if resp.Code != c.status {
				t.Errorf("GET %s = %d, quero %d", c.rota, resp.Code, c.status)
			}
		})
	}
}

func TestVersao(t *testing.T) {
	resp := pedir(t, New(bancoFalso{}, "abc123"), "/version")
	if resp.Body.String() != "abc123" {
		t.Errorf("GET /version = %q, quero %q", resp.Body.String(), "abc123")
	}
}

func TestOutraOrigemNaoGrava(t *testing.T) {
	h := New(bancoFalso{}, "dev")
	casos := map[string]map[string]string{
		"Origin de outro site":   {"Origin": "https://malicioso.example"},
		"Sec-Fetch-Site de fora": {"Sec-Fetch-Site": "cross-site"},
	}
	for nome, cabecalhos := range casos {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/sessao", nil)
		for k, v := range cabecalhos {
			req.Header.Set(k, v)
		}
		resp := httptest.NewRecorder()
		h.ServeHTTP(resp, req)
		if resp.Code != http.StatusForbidden {
			t.Errorf("%s = %d, quero 403", nome, resp.Code)
		}
	}
}
