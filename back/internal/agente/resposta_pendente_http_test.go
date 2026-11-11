package agente

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Spec 053 pela HTTP: sem sessão 401, atendente no interruptor 403, outro escritório 404 (nunca 403).
func TestAssistidoHTTP_SessaoPapelETenant(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "texto")), iateste.Texto(""))
	m, quem := c.assistido(t)
	conv := c.receber(t, "5511900005310", "oi")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	outro := novoTenant(t, c.pool)
	v := sessoesFalsas{
		"atend": {TenantID: c.tenant, UsuarioID: quem, Papel: sessao.Atendente},
		"admin": {TenantID: c.tenant, UsuarioID: novoUsuario(t, c.pool, c.tenant, "Admin"), Papel: sessao.Admin},
		"outro": {TenantID: outro, UsuarioID: novoUsuario(t, c.pool, outro, "Outro"), Papel: sessao.Admin},
	}
	h := servidor.New(nil, "dev", append(m.Rotas(v), m.RotasRespostaPendente(v, c.fila)...)...)
	chamar := func(metodo, caminho, cookie, corpo string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
		if cookie != "" {
			req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: cookie, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
		}
		req.Header.Set("Content-Type", "application/json")
		resp := httptest.NewRecorder()
		h.ServeHTTP(resp, req)
		return resp
	}
	rascunho := "/v1/conversas/" + conv.String() + "/rascunho-do-agente"
	casos := []struct {
		nome, metodo, caminho, cookie, corpo string
		quero                                int
	}{
		{"sem sessão", http.MethodGet, rascunho, "", "", http.StatusUnauthorized},
		{"sem sessão no enviar", http.MethodPost, rascunho + "/enviar", "", "", http.StatusUnauthorized},
		{"atendente no interruptor", http.MethodPut, "/v1/agentes/atendimento/modo-assistido", "atend", `{"modoAssistido":false}`, http.StatusForbidden},
		{"outro escritório vê", http.MethodGet, rascunho, "outro", "", http.StatusNotFound},
		{"outro escritório envia", http.MethodPost, rascunho + "/enviar", "outro", "", http.StatusNotFound},
		{"outro escritório descarta", http.MethodDelete, rascunho, "outro", "", http.StatusNotFound},
		{"editar vazio", http.MethodPatch, rascunho, "atend", `{"texto":" "}`, http.StatusBadRequest},
		{"vê o rascunho", http.MethodGet, rascunho, "atend", "", http.StatusOK},
		{"edita", http.MethodPatch, rascunho, "atend", `{"texto":"novo"}`, http.StatusOK},
		{"envia", http.MethodPost, rascunho + "/enviar", "atend", "", http.StatusOK},
		{"sem rascunho", http.MethodGet, rascunho, "atend", "", http.StatusNoContent},
	}
	for _, k := range casos {
		if resp := chamar(k.metodo, k.caminho, k.cookie, k.corpo); resp.Code != k.quero {
			t.Errorf("%s = %d %s, quero %d", k.nome, resp.Code, resp.Body, k.quero)
		}
	}
	if got := c.meta.enviados(); len(got) != 1 || got[0] != "novo" {
		t.Errorf("enviados = %q", got)
	}
	resp := chamar(http.MethodPut, "/v1/agentes/atendimento/modo-assistido", "admin", `{"modoAssistido":false}`)
	var a agenteJSON
	if err := json.Unmarshal(resp.Body.Bytes(), &a); resp.Code != http.StatusOK || err != nil || a.ModoAssistido {
		t.Errorf("desligar = %d %s", resp.Code, resp.Body)
	}
}
