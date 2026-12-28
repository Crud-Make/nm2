package usuario_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

const senhaNova = "senha-trocada-456"

func trocarSenha(t *testing.T, h http.Handler, c *http.Cookie, atual, nova string) int {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/eu/senha",
		strings.NewReader(`{"senhaAtual":"`+atual+`","senhaNova":"`+nova+`"}`))
	req.AddCookie(c)
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, req)
	return resp.Code
}

// Spec 002, item 14: trocar a senha encerra as outras sessões da pessoa, mantém a atual e não toca nas dos colegas.
func TestTrocarSenha_EncerraAsOutrasSessoes(t *testing.T) {
	pool, h := montarComConfig(t)
	email, tenant := novoAdmin(t, pool, "Escritório A")
	colega := "colega-" + tenant.String() + "@exemplo.invalid"
	if err := usuario.Criar(t.Context(), pool, tenant, usuario.Novo{Email: colega, Nome: "Bia", Papel: sessao.Atendente, Senha: senha}); err != nil {
		t.Fatal(err)
	}
	atual, outra, terceira := cookieDe(t, entrar(t, h, email, senha)), cookieDe(t, entrar(t, h, email, senha)), cookieDe(t, entrar(t, h, email, senha))
	bia := cookieDe(t, entrar(t, h, colega, senha))

	if st := trocarSenha(t, h, atual, "senha-errada-123", senhaNova); st != http.StatusUnprocessableEntity {
		t.Fatalf("senha atual errada = %d, quero 422", st)
	}
	if st := pedir(t, h, http.MethodGet, "/v1/eu", outra).Code; st != http.StatusOK {
		t.Fatalf("troca recusada derrubou a outra sessão: %d", st)
	}
	if st := trocarSenha(t, h, atual, senha, senhaNova); st != http.StatusNoContent {
		t.Fatalf("trocar = %d, quero 204", st)
	}
	for nome, caso := range map[string]struct {
		cookie *http.Cookie
		quero  int
	}{
		"atual": {atual, http.StatusOK}, "colega": {bia, http.StatusOK},
		"outra": {outra, http.StatusUnauthorized}, "terceira": {terceira, http.StatusUnauthorized},
	} {
		if st := pedir(t, h, http.MethodGet, "/v1/eu", caso.cookie).Code; st != caso.quero {
			t.Errorf("sessão %s = %d, quero %d", nome, st, caso.quero)
		}
	}
	if st := entrar(t, h, email, senha).Code; st != http.StatusUnauthorized {
		t.Errorf("senha antiga ainda entra: %d", st)
	}
	if st := entrar(t, h, email, senhaNova).Code; st != http.StatusOK {
		t.Errorf("senha nova = %d, quero 200", st)
	}
}
