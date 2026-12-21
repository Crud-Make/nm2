package agente

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 094, cenário 33: padrão desligada; só admin lê e troca (401 sem sessão, 403 atendente); a troca é auditada;
// a chave de um escritório não liga a do outro.
func TestConsultaEstruturada_ChavePorEscritorio(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	var tenant, outro, admin pgtype.UUID
	for _, p := range []*pgtype.UUID{&tenant, &outro} {
		if err := pool.QueryRow(ctx, `INSERT INTO tenants (nome) VALUES ('t') RETURNING id`).Scan(p); err != nil {
			t.Fatal(err)
		}
	}
	admin.Valid, admin.Bytes[0] = true, 9
	var auditadas []equipe.Registro
	c := NovaConsultaEstruturada(pool, func(_ context.Context, _ sessao.Identidade, r equipe.Registro) { auditadas = append(auditadas, r) })
	pedir := func(papel sessao.Papel, metodo, corpo string, cookie bool) (int, string) {
		mux := http.NewServeMux()
		for _, r := range c.Rotas(validadorFixo{sessao.Identidade{TenantID: tenant, UsuarioID: admin, Papel: papel}}) {
			mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
		}
		req := httptest.NewRequestWithContext(ctx, metodo, "/v1/caco/consulta-estruturada", strings.NewReader(corpo))
		req.Header.Set("Content-Type", "application/json")
		if cookie {
			req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: "token", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		return w.Code, strings.TrimSpace(w.Body.String())
	}
	casos := []struct {
		papel         sessao.Papel
		metodo, corpo string
		cookie        bool
		quer          int
		corpoEsperado string
	}{
		{sessao.Admin, http.MethodGet, "", false, http.StatusUnauthorized, ""},
		{sessao.Atendente, http.MethodGet, "", true, http.StatusForbidden, ""},
		{sessao.Atendente, http.MethodPut, `{"ligada":true}`, true, http.StatusForbidden, ""},
		{sessao.Admin, http.MethodGet, "", true, http.StatusOK, `{"ligada":false}`},
		{sessao.Admin, http.MethodPut, `{}`, true, http.StatusBadRequest, ""},
		{sessao.Admin, http.MethodPut, `{"ligada":true,"x":1}`, true, http.StatusBadRequest, ""},
		{sessao.Admin, http.MethodPut, `{"ligada":true}`, true, http.StatusOK, `{"ligada":true}`},
		{sessao.Admin, http.MethodGet, "", true, http.StatusOK, `{"ligada":true}`},
	}
	for _, p := range casos {
		if code, corpo := pedir(p.papel, p.metodo, p.corpo, p.cookie); code != p.quer || (p.corpoEsperado != "" && corpo != p.corpoEsperado) {
			t.Fatalf("%s %s %s: %d %s, quero %d %s", p.papel, p.metodo, p.corpo, code, corpo, p.quer, p.corpoEsperado)
		}
	}
	if len(auditadas) != 1 || auditadas[0].Ferramenta != FerramentaChaveConsulta || auditadas[0].Motivo != "ligada" || auditadas[0].Origem != "http" {
		t.Fatalf("troca auditada uma vez: %+v", auditadas)
	}
	if l, err := c.Ligada(ctx, outro); err != nil || l {
		t.Fatalf("a chave de um escritório ligou a do outro: %v %v", l, err)
	}
}
