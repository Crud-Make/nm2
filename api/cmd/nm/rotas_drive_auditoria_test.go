package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Spec 089: auditoria e pastas permitidas sem sessão válida respondem 401, sem chegar ao módulo.
func TestDriveAuditoriaSemSessao401(t *testing.T) {
	mux := http.NewServeMux()
	for _, r := range rotasDriveAuditoria(validadorRecusa{}, drive.New(nil, nil, nil, nil, nil)) {
		mux.Handle(r.Metodo+" "+r.Caminho, r.Handler)
	}
	for _, c := range []struct{ metodo, caminho, corpo string }{
		{http.MethodGet, "/v1/conexoes/drive/auditoria?pasta=1AbCdEfGhIjK", ""},
		{http.MethodGet, "/v1/conexoes/drive/pastas", ""},
		{http.MethodPut, "/v1/conexoes/drive/pastas", `{"pastas":[]}`},
	} {
		for _, cookie := range []bool{false, true} {
			req := httptest.NewRequestWithContext(t.Context(), c.metodo, c.caminho, strings.NewReader(c.corpo))
			if cookie {
				req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: "invalido", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
			}
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Errorf("%s %s cookie=%v: %d", c.metodo, c.caminho, cookie, rec.Code)
			}
		}
	}
}
