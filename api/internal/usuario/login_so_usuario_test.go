package usuario_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// montarSoUsuario é o montar com o LOGIN_SO_USUARIO dado (spec 058, parte B); nomes nil deixa o modo desligado.
func montarSoUsuario(t *testing.T, nomes func(*pgxpool.Pool) map[string]string) (*pgxpool.Pool, http.Handler) {
	t.Helper()
	pool := testebanco.Pool(t)
	m := usuario.New(pool)
	m.UsarLoginSoUsuario(nomes(pool))
	mux := http.NewServeMux()
	for _, r := range m.Rotas() {
		mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	}
	return pool, mux
}

// entrarCom manda o corpo como veio, para cobrir os campos ausentes.
func entrarCom(t *testing.T, h http.Handler, campos map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	corpo, _ := json.Marshal(campos) // map de string sempre serializa
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/sessao", bytes.NewReader(corpo)))
	return resp
}

func TestLoginSoUsuario_NomeDaListaEntraSemSenha(t *testing.T) {
	var email string
	pool, h := montarSoUsuario(t, func(p *pgxpool.Pool) map[string]string {
		email, _ = novoAdmin(t, p, "Escritório A")
		return map[string]string{"thiago": email}
	})
	resp := entrarCom(t, h, map[string]string{"usuario": "  THIAGO "})
	if resp.Code != http.StatusOK {
		t.Fatalf("login só com o usuário = %d %s, quero 200", resp.Code, resp.Body.String())
	}
	c := cookieDe(t, resp)
	var dono string
	err := pool.QueryRow(t.Context(), "SELECT u.email FROM sessoes s JOIN usuarios u ON u.id = s.usuario_id WHERE s.token_hash = sha256($1::text::bytea)", c.Value).Scan(&dono)
	if err != nil || dono != email {
		t.Errorf("sessão de %q (%v), quero %q", dono, err, email)
	}
	if eu := pedir(t, h, http.MethodGet, "/v1/eu", c); eu.Code != http.StatusOK {
		t.Errorf("GET /v1/eu com o cookie = %d, quero 200", eu.Code)
	}
}

func TestLoginSoUsuario_Recusas(t *testing.T) {
	casos := []struct {
		nome  string
		nomes func(*pgxpool.Pool) map[string]string
	}{
		{"nome fora da lista", func(p *pgxpool.Pool) map[string]string {
			email, _ := novoAdmin(t, p, "Escritório A")
			return map[string]string{"ana": email}
		}},
		{"modo desligado", func(*pgxpool.Pool) map[string]string { return nil }},
		{"usuário inexistente", func(*pgxpool.Pool) map[string]string {
			return map[string]string{"thiago": "ninguem@exemplo.invalid"}
		}},
		{"usuário inativo", func(p *pgxpool.Pool) map[string]string {
			email, _ := novoAdmin(t, p, "Escritório A")
			if _, err := p.Exec(t.Context(), "UPDATE usuarios SET ativo = false WHERE email = $1", email); err != nil {
				t.Fatal(err)
			}
			return map[string]string{"thiago": email}
		}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			pool, h := montarSoUsuario(t, c.nomes)
			email, _ := novoAdmin(t, pool, "Escritório B")
			errada := entrar(t, h, email, "senha-errada-123")
			resp := entrarCom(t, h, map[string]string{"usuario": "thiago"})
			if resp.Code != http.StatusUnauthorized || resp.Body.String() != errada.Body.String() {
				t.Errorf("= %d %q, quero 401 igual à senha errada %q", resp.Code, resp.Body.String(), errada.Body.String())
			}
			if len(resp.Result().Cookies()) != 0 {
				t.Error("recusa gravou cookie")
			}
		})
	}
}

func TestLoginSoUsuario_ContaNoLimitePorIP(t *testing.T) {
	_, h := montarSoUsuario(t, func(p *pgxpool.Pool) map[string]string {
		email, _ := novoAdmin(t, p, "Escritório A")
		return map[string]string{"thiago": email}
	})
	for range 30 {
		if resp := entrarCom(t, h, map[string]string{"usuario": "fulano"}); resp.Code != http.StatusUnauthorized {
			t.Fatalf("nome fora da lista = %d, quero 401", resp.Code)
		}
	}
	if resp := entrarCom(t, h, map[string]string{"usuario": "thiago"}); resp.Code != http.StatusTooManyRequests || resp.Header().Get("Retry-After") == "" {
		t.Errorf("31ª tentativa do mesmo IP = %d, quero 429", resp.Code)
	}
}

func TestLoginSoUsuario_EmailESenhaContinuam(t *testing.T) {
	var email string
	_, h := montarSoUsuario(t, func(p *pgxpool.Pool) map[string]string {
		email, _ = novoAdmin(t, p, "Escritório A")
		return map[string]string{"thiago": email}
	})
	if resp := entrar(t, h, email, senha); resp.Code != http.StatusOK {
		t.Errorf("e-mail e senha com o modo ligado = %d, quero 200", resp.Code)
	}
	if resp := entrarCom(t, h, map[string]string{"usuario": "", "email": email, "senha": senha}); resp.Code != http.StatusOK {
		t.Errorf("usuario vazio com e-mail e senha = %d, quero 200", resp.Code)
	}
}

func TestLoginSoUsuario_SemUsuarioContinuaExigindoSenha(t *testing.T) {
	var email string
	_, h := montarSoUsuario(t, func(p *pgxpool.Pool) map[string]string {
		email, _ = novoAdmin(t, p, "Escritório A")
		return map[string]string{"thiago": email}
	})
	for _, corpo := range []map[string]string{{"email": email}, {"email": email, "senha": ""}, {"usuario": "   "}, {}} {
		if resp := entrarCom(t, h, corpo); resp.Code != http.StatusUnauthorized || len(resp.Result().Cookies()) != 0 {
			t.Errorf("corpo %v = %d, quero 401 sem cookie", corpo, resp.Code)
		}
	}
}
