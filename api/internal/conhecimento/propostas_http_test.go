package conhecimento

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Item 3: só a direção lista, aprova e recusa, e só no próprio escritório.
func TestPropostasHTTP_SoADirecaoDoEscritorio(t *testing.T) {
	b := novaBasePropostas(t)
	membro := b.membro(t, "Bia Teste")
	b.sugerir(t, membro, perguntaAdmissao, "RG e CPF.")
	id := b.unica(t).String()
	h := servidor.New(nil, "teste", b.s.RotasPropostas(sessoesFalsas{"admin": b.a, "membro": membro, "outro": b.b})...)
	const base = "/v1/conhecimento/propostas"
	for _, c := range []struct {
		quem, metodo, caminho, corpo string
		quer                         int
	}{
		{"", http.MethodGet, base, "", 401},
		{"membro", http.MethodGet, base, "", 403},
		{"membro", http.MethodPost, base + "/" + id + "/aprovar", `{}`, 403},
		{"membro", http.MethodPost, base + "/" + id + "/recusar", `{"motivo":"x"}`, 403},
		{"outro", http.MethodGet, base + "/" + id + "/parecidos", "", 404},
		{"outro", http.MethodPost, base + "/" + id + "/aprovar", `{}`, 404},
		{"outro", http.MethodPost, base + "/" + id + "/recusar", `{"motivo":"x"}`, 404},
		{"admin", http.MethodPost, base + "/" + id + "/recusar", `{"motivo":" "}`, 400},
		{"admin", http.MethodPost, base + "/" + id + "/aprovar", `{"valeAte":"2020-01-01"}`, 422},
		{"admin", http.MethodPost, base + "/" + id + "/aprovar", `{"substitui":"Isto não existe?"}`, 409},
		{"admin", http.MethodGet, base, "", 200},
		{"admin", http.MethodPost, base + "/" + id + "/aprovar", `{"valeAte":"2099-12-31"}`, 204},
		{"admin", http.MethodPost, base + "/" + id + "/aprovar", `{}`, 409},
	} {
		req := httptest.NewRequestWithContext(t.Context(), c.metodo, c.caminho, strings.NewReader(c.corpo))
		req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: c.quem, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
		resp := httptest.NewRecorder()
		h.ServeHTTP(resp, req)
		if resp.Code != c.quer {
			t.Errorf("%s %s %s %s = %d, quero %d: %s", c.quem, c.metodo, c.caminho, c.corpo, resp.Code, c.quer, resp.Body)
		}
	}
	if fora, err := b.s.ListarPropostas(t.Context(), b.b.TenantID, true); err != nil || len(fora) != 0 {
		t.Fatalf("outro escritório viu %+v (%v)", fora, err)
	}
	if h := b.fila(t, true); len(h) != 1 || h[0].ValeAte != "2099-12-31" {
		t.Fatalf("histórico = %+v", h)
	}
}
