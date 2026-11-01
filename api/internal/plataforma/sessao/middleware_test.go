package sessao

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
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
