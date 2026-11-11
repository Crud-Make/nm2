package midia

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

func pedirPublica(ctx context.Context, m *Modulo, token string) *httptest.ResponseRecorder {
	r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/v1/midias-publicas/"+token, nil)
	r.SetPathValue("token", token)
	w := httptest.NewRecorder()
	m.BaixarPublica(w, r)
	return w
}

// O link do envio pelo Instagram serve o arquivo sem sessão; adulterado ou vencido é 404.
func TestBaixarPublica(t *testing.T) {
	pool := testebanco.Pool(t)
	m := novoModulo(t, pool)
	tenant, mensagem := mensagemRecebida(t, pool)
	guardarPNG(t, m, tenant, mensagem, "")

	url := m.URLPublica(tenant, mensagem)
	token, ok := strings.CutPrefix(url, "https://api.exemplo.invalid/v1/midias-publicas/")
	if !ok {
		t.Fatalf("URLPublica = %q", url)
	}
	if w := pedirPublica(t.Context(), m, token); w.Code != http.StatusOK || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("token válido: status %d", w.Code)
	}
	adulterado := []byte(token)
	adulterado[3] ^= 1
	vencido := m.assinar(tenant, mensagem, time.Now().Add(-time.Second))
	for nome, tk := range map[string]string{"adulterado": string(adulterado), "vencido": vencido, "lixo": "abc"} {
		if w := pedirPublica(t.Context(), m, tk); w.Code != http.StatusNotFound {
			t.Errorf("token %s: status %d, quero 404", nome, w.Code)
		}
	}
}
