package historico

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// permValidador devolve a identidade guardada para o token do cookie.
type permValidador map[string]sessao.Identidade

func (v permValidador) Validar(_ context.Context, hash []byte) (sessao.Identidade, error) {
	for token, id := range v {
		if string(sessao.HashToken(token)) == string(hash) {
			return id, nil
		}
	}
	return sessao.Identidade{}, sessao.ErrSemSessao
}

// Sem sessão 401, atendente 403, fotografia de outro escritório 404, versão velha 409; cada chamada do admin auditada.
func TestRotasPermissoesSegurancaEAuditoria(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := permDeTesteEscritorio(t, pool), permDeTesteEscritorio(t, pool)
	var aud []Auditoria
	m := permDeTesteModulo(pool, &aud)
	mux := http.NewServeMux()
	for _, r := range m.RotasPermissoes(permValidador{"adm": a.adm, "at": a.at, "admB": b.adm}) {
		mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	}
	pedir := func(token, metodo, caminho, corpo string) int {
		req := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
		if token != "" {
			req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: token, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		return w.Code
	}
	base := "/v1/historico/fotografias/" + a.foto.String()
	lote := `{"idsExternos":["r1"],"versaoPermissoes":0,"area":{"estado":"liberada_admin"}}`
	casos := []struct {
		nome, token, metodo, caminho, corpo string
		status                              int
	}{
		{"sem sessão", "", http.MethodGet, base + "/permissoes", "", 401},
		{"atendente lista", "at", http.MethodGet, base + "/permissoes", "", 403},
		{"atendente reconcilia", "at", http.MethodGet, base + "/reconciliacao", "", 403},
		{"atendente valida", "at", http.MethodPut, base + "/permissoes", lote, 403},
		{"outro tenant", "admB", http.MethodGet, base + "/reconciliacao", "", 404},
		{"outro tenant valida", "admB", http.MethodPut, base + "/permissoes", lote, 404},
		{"campo estranho", "adm", http.MethodPut, base + "/permissoes", `{"idsExternos":["r1"],"x":1}`, 400},
		{"tamanho fora", "adm", http.MethodGet, base + "/permissoes?tamanho=101", "", 400},
		{"categoria estranha", "adm", http.MethodGet, base + "/reconciliacao?categoria=x", "", 400},
		{"valida", "adm", http.MethodPut, base + "/permissoes", lote, 200},
		{"versão velha", "adm", http.MethodPut, base + "/permissoes", lote, 409},
		{"lista", "adm", http.MethodGet, base + "/permissoes?situacao=restrito", "", 200},
		{"reconcilia", "adm", http.MethodGet, base + "/reconciliacao?categoria=em_todos", "", 200},
	}
	for _, c := range casos {
		if s := pedir(c.token, c.metodo, c.caminho, c.corpo); s != c.status {
			t.Errorf("%s: status %d, quero %d", c.nome, s, c.status)
		}
	}
	if len(aud) != 7 {
		t.Fatalf("auditorias = %d, quero 7 (as chamadas que passaram do papel)", len(aud))
	}
	for _, x := range aud {
		if x.Origem != "http" || x.Resultado == "" {
			t.Errorf("auditoria sem origem ou resultado: %+v", x)
		}
	}
	if aud[3].Ferramenta != "validar_permissoes_historicas" || aud[3].Resultado != "ok" || aud[4].Resultado != "recusada" {
		t.Errorf("auditoria da validação: %+v / %+v", aud[3], aud[4])
	}
}
