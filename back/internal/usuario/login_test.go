package usuario_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/usuario"
)

func TestLoginCertoAbreSessao(t *testing.T) {
	pool, h := montar(t)
	email, _ := novoAdmin(t, pool, "Escritório A")
	resp := entrar(t, h, "  "+strings.ToUpper(email)+" ", senha)
	if resp.Code != http.StatusOK {
		t.Fatalf("login = %d, quero 200", resp.Code)
	}
	c := cookieDe(t, resp)
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.Domain != "" {
		t.Errorf("cookie sem os atributos da spec: %+v", c)
	}
	if strings.Contains(resp.Body.String(), c.Value) {
		t.Error("o token apareceu no corpo")
	}
	var n int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM sessoes WHERE token_hash = sha256($1::text::bytea)", c.Value).Scan(&n); err != nil || n != 1 {
		t.Errorf("sessão gravada pelo hash = %d (%v), quero 1", n, err)
	}
	if outra := cookieDe(t, entrar(t, h, email, senha)); outra.Value == c.Value {
		t.Error("login novo reaproveitou o token")
	}
}

func TestLoginNaoDizSeOEmailExiste(t *testing.T) {
	pool, h := montar(t)
	email, _ := novoAdmin(t, pool, "Escritório A")
	errada := entrar(t, h, email, "senha-errada-123")
	inexistente := entrar(t, h, "ninguem@exemplo.invalid", senha)
	if errada.Code != http.StatusUnauthorized || inexistente.Code != http.StatusUnauthorized {
		t.Fatalf("senha errada = %d, inexistente = %d, quero 401 nos dois", errada.Code, inexistente.Code)
	}
	if errada.Body.String() != inexistente.Body.String() {
		t.Errorf("corpos diferentes: %q x %q", errada.Body.String(), inexistente.Body.String())
	}
	if _, err := pool.Exec(t.Context(), "UPDATE usuarios SET ativo = false WHERE email = $1", email); err != nil {
		t.Fatal(err)
	}
	if desativado := entrar(t, h, email, senha); desativado.Body.String() != errada.Body.String() {
		t.Errorf("desativado = %d %q, quero igual à senha errada", desativado.Code, desativado.Body.String())
	}
}

func TestSextaFalhaBloqueiaMesmoComSenhaCerta(t *testing.T) {
	pool, h := montar(t)
	email, _ := novoAdmin(t, pool, "Escritório A")
	for range 5 {
		entrar(t, h, email, "senha-errada-123")
	}
	resp := entrar(t, h, email, senha)
	if resp.Code != http.StatusTooManyRequests || resp.Header().Get("Retry-After") == "" {
		t.Errorf("6ª tentativa = %d (Retry-After %q), quero 429", resp.Code, resp.Header().Get("Retry-After"))
	}
}

func TestSucessoZeraAsFalhas(t *testing.T) {
	pool, h := montar(t)
	email, _ := novoAdmin(t, pool, "Escritório A")
	for range 4 {
		entrar(t, h, email, "senha-errada-123")
	}
	entrar(t, h, email, senha)
	for range 4 {
		entrar(t, h, email, "senha-errada-123")
	}
	if resp := entrar(t, h, email, senha); resp.Code != http.StatusOK {
		t.Errorf("login depois de zerar = %d, quero 200", resp.Code)
	}
}

func TestLogoutRevoga(t *testing.T) {
	pool, h := montar(t)
	email, _ := novoAdmin(t, pool, "Escritório A")
	c := cookieDe(t, entrar(t, h, email, senha))
	if resp := pedir(t, h, http.MethodDelete, "/v1/sessao", c); resp.Code != http.StatusNoContent {
		t.Fatalf("logout = %d, quero 204", resp.Code)
	}
	for _, rota := range []struct{ metodo, caminho string }{{http.MethodDelete, "/v1/sessao"}, {http.MethodGet, "/v1/eu"}} {
		if resp := pedir(t, h, rota.metodo, rota.caminho, c); resp.Code != http.StatusUnauthorized {
			t.Errorf("%s %s depois do logout = %d, quero 401", rota.metodo, rota.caminho, resp.Code)
		}
	}
}

func TestEuSoEnxergaOProprioEscritorio(t *testing.T) {
	pool, h := montar(t)
	emailA, tenantA := novoAdmin(t, pool, "Escritório A")
	emailB, _ := novoAdmin(t, pool, "Escritório B")
	cookieDe(t, entrar(t, h, emailB, senha))
	resp := pedir(t, h, http.MethodGet, "/v1/eu", cookieDe(t, entrar(t, h, emailA, senha)))
	var eu struct {
		Email, Papel string
		Escritorio   struct{ ID, Nome string }
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &eu); err != nil {
		t.Fatalf("GET /v1/eu = %d %q: %v", resp.Code, resp.Body.String(), err)
	}
	if eu.Email != emailA || eu.Papel != "admin" || eu.Escritorio.ID != tenantA.String() || eu.Escritorio.Nome != "Escritório A" {
		t.Errorf("A viu %+v, quero só os próprios dados", eu)
	}
	if strings.Contains(resp.Body.String(), emailB) || strings.Contains(resp.Body.String(), "Escritório B") {
		t.Error("a resposta de A cita o escritório B")
	}
}

func TestNomesNaoCruzaEscritorio(t *testing.T) {
	pool, _ := montar(t)
	m := usuario.New(pool)
	_, tenantA := novoAdmin(t, pool, "Escritório A")
	_, tenantB := novoAdmin(t, pool, "Escritório B")
	var idA, idB pgtype.UUID
	for tenant, id := range map[pgtype.UUID]*pgtype.UUID{tenantA: &idA, tenantB: &idB} {
		if err := pool.QueryRow(t.Context(), "SELECT id FROM usuarios WHERE tenant_id = $1", tenant).Scan(id); err != nil {
			t.Fatal(err)
		}
	}
	nomes, err := m.Nomes(t.Context(), tenantA, []pgtype.UUID{idA, idB})
	if err != nil {
		t.Fatal(err)
	}
	if len(nomes) != 1 || nomes[idA] != "Ana" {
		t.Errorf("Nomes pelo tenant A = %v, quero só o admin de A", nomes)
	}
}
