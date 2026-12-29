package sessao

import (
	"bytes"
	"context"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
)

type validadorFalso struct {
	id  Identidade
	err error
}

func (v validadorFalso) Validar(context.Context, []byte) (Identidade, error) { return v.id, v.err }

func TestProteger(t *testing.T) {
	casos := []struct {
		nome   string
		cookie bool
		v      validadorFalso
		minimo Papel
		status int
	}{
		{"sem cookie", false, validadorFalso{}, Atendente, http.StatusUnauthorized},
		{"sessão inválida", true, validadorFalso{err: ErrSemSessao}, Atendente, http.StatusUnauthorized},
		{"falha do banco não vaza", true, validadorFalso{err: errors.New("SQLSTATE 08006")}, Atendente, http.StatusInternalServerError},
		{"atendente em rota admin", true, validadorFalso{id: Identidade{Papel: Atendente}}, Admin, http.StatusForbidden},
		{"papel desconhecido", true, validadorFalso{id: Identidade{Papel: "dono"}}, Atendente, http.StatusForbidden},
		{"gestor em rota admin", true, validadorFalso{id: Identidade{Papel: Gestor}}, Admin, http.StatusForbidden},
		{"gestor em rota de atendente", true, validadorFalso{id: Identidade{Papel: Gestor}}, Atendente, http.StatusOK},
		{"admin em rota de atendente", true, validadorFalso{id: Identidade{Papel: Admin}}, Atendente, http.StatusOK},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			h := Proteger(c.v, c.minimo, limite.Novo(10, time.Minute), func(_ http.ResponseWriter, r *http.Request) {
				if _, ok := TenantID(r.Context()); !ok {
					t.Error("handler sem identidade no contexto")
				}
			})
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			if c.cookie {
				req.AddCookie(&http.Cookie{Name: NomeCookie, Value: "token", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
			}
			resp := httptest.NewRecorder()
			h(resp, req)
			if resp.Code != c.status {
				t.Errorf("status = %d, quero %d", resp.Code, c.status)
			}
		})
	}
}

// O X-Forwarded-For só vale vindo do loopback (o Caddy), e dele só o último valor; de fora, é ignorado.
func TestIPDoCliente(t *testing.T) {
	casos := []struct {
		nome, remoto string
		xff          []string
		quero        string
	}{
		{"loopback com XFF usa o último", "127.0.0.1:41000", []string{"6.6.6.6, 203.0.113.9"}, "203.0.113.9"},
		{"loopback com dois cabeçalhos usa o último", "127.0.0.1:41000", []string{"6.6.6.6", "203.0.113.9"}, "203.0.113.9"},
		{"loopback IPv6", "[::1]:41000", []string{"2001:db8::1"}, "2001:db8::1"},
		{"loopback sem XFF", "127.0.0.1:41000", nil, "127.0.0.1"},
		{"loopback com XFF inválido", "127.0.0.1:41000", []string{"lixo"}, "127.0.0.1"},
		{"de fora com XFF forjado ignora", "198.51.100.4:5000", []string{"203.0.113.9"}, "198.51.100.4"},
		{"de fora sem XFF", "198.51.100.4:5000", nil, "198.51.100.4"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			r.RemoteAddr = c.remoto
			for _, v := range c.xff {
				r.Header.Add("X-Forwarded-For", v)
			}
			if got := IPDoCliente(r); got != c.quero {
				t.Errorf("IPDoCliente = %q, quero %q", got, c.quero)
			}
		})
	}
}

// Atrás do Caddy, dois clientes com IPs diferentes têm limites separados, não um só para 127.0.0.1.
func TestLimitarPorIPAtrasDoProxy(t *testing.T) {
	h := LimitarPorIP(limite.Novo(1, time.Minute), func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	pedir := func(xff string) int {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
		r.RemoteAddr = "127.0.0.1:41000"
		r.Header.Set("X-Forwarded-For", xff)
		w := httptest.NewRecorder()
		h(w, r)
		return w.Code
	}
	if a, b, a2 := pedir("203.0.113.1"), pedir("203.0.113.2"), pedir("203.0.113.1"); a != 204 || b != 204 || a2 != 429 {
		t.Errorf("códigos = %d %d %d, quero 204 204 429", a, b, a2)
	}
}

func TestProtegerApagaTemporarioDoEnvio(t *testing.T) {
	pasta := t.TempDir()
	t.Setenv("TMPDIR", pasta)
	var corpo bytes.Buffer
	m := multipart.NewWriter(&corpo)
	parte, err := m.CreateFormFile("arquivo", "x.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parte.Write(make([]byte, 1<<20)); err != nil {
		t.Fatal(err)
	}
	if err := m.Close(); err != nil {
		t.Fatal(err)
	}
	temporarios := func() int {
		nomes, err := filepath.Glob(filepath.Join(pasta, "multipart-*"))
		if err != nil {
			t.Fatal(err)
		}
		return len(nomes)
	}
	durante := 0
	v := validadorFalso{id: Identidade{Papel: Atendente}}
	h := Proteger(v, Atendente, limite.Novo(10, time.Minute), func(_ http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1); err != nil {
			t.Error(err)
		}
		durante = temporarios()
	})
	r := httptest.NewRequest(http.MethodPost, "/", &corpo)
	r.Header.Set("Content-Type", m.FormDataContentType())
	r.AddCookie(&http.Cookie{Name: NomeCookie, Value: "t"})
	h(httptest.NewRecorder(), r)
	if depois := temporarios(); durante != 1 || depois != 0 {
		t.Fatalf("temporários durante=%d depois=%d, quero 1 e 0", durante, depois)
	}
}
