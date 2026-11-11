package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/busca"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

type validadorRecusa struct{}

func (validadorRecusa) Validar(context.Context, []byte) (sessao.Identidade, error) {
	return sessao.Identidade{}, sessao.ErrSemSessao
}

// Security Gate da spec 056: sem sessão 401; corpo acima do corpo-max 413; nenhum detalhe interno no corpo.
func TestSecurityGateDaBusca(t *testing.T) {
	mux := http.NewServeMux()
	for _, r := range busca.Rotas(validadorRecusa{}, &busca.Busca{}, &busca.Investigador{}) {
		mux.Handle(r.Metodo+" "+r.Caminho, r.Handler)
	}
	casos := []struct {
		nome, metodo, caminho, corpo string
		cookie                       bool
		status                       int
	}{
		{"texto sem sessão", http.MethodGet, "/v1/busca?q=maria", "", false, http.StatusUnauthorized},
		{"texto sessão inválida", http.MethodGet, "/v1/busca?q=maria", "", true, http.StatusUnauthorized},
		{"ia sem sessão", http.MethodPost, "/v1/busca/ia", `{"pergunta":"maria"}`, false, http.StatusUnauthorized},
		{"ia corpo grande", http.MethodPost, "/v1/busca/ia", strings.Repeat("x", 16385), true, http.StatusRequestEntityTooLarge},
	}
	for _, c := range casos {
		req := httptest.NewRequestWithContext(t.Context(), c.metodo, c.caminho, strings.NewReader(c.corpo))
		if c.cookie {
			req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: "x", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != c.status || strings.Contains(w.Body.String(), "pgx") || strings.Contains(w.Body.String(), "SELECT") {
			t.Errorf("%s: status %d, corpo %s", c.nome, w.Code, w.Body.String())
		}
	}
}
