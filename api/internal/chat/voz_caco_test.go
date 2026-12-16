package chat

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Spec 079: a resposta do Caco em voz; o provedor é falso.

type falanteFalso struct {
	mu     sync.Mutex
	textos []string
}

func (f *falanteFalso) Falar(_ context.Context, _ pgtype.UUID, texto string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.textos = append(f.textos, texto)
	return []byte("ID3mp3-falso"), nil
}

func (m mesa) ouvirVoz(t *testing.T, token, mensagem string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/chat/mensagens/"+mensagem+"/voz", nil)
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	w := httptest.NewRecorder()
	m.h.ServeHTTP(w, r)
	return w
}

// Gera uma vez com o markdown limpo e serve do cache; outra pessoa, outro tenant e sem sessão não ouvem.
func TestVozCaco(t *testing.T) {
	m := novaMesa(t)
	_, conversa := m.abrirAgente(t, "ana")
	var c pgtype.UUID
	_ = c.Scan(conversa)
	msg := m.responder(t, m.tenantDe(t, "ana"), c, "**Oxe**, veja o [processo](http://x) `123`", pgtype.UUID{})
	for range 2 {
		if w := m.ouvirVoz(t, "ana", msg.ID); w.Code != http.StatusOK || w.Body.String() != "ID3mp3-falso" {
			t.Fatalf("voz = %d %q", w.Code, w.Body.String())
		}
	}
	if len(m.falante.textos) != 1 || m.falante.textos[0] != "Oxe, veja o processo 123" {
		t.Errorf("falas = %q, quero uma só e limpa", m.falante.textos)
	}
	for _, quem := range []string{"bia", "beto"} {
		if w := m.ouvirVoz(t, quem, msg.ID); w.Code != http.StatusNotFound {
			t.Errorf("%s = %d, quero 404", quem, w.Code)
		}
	}
	if w := m.ouvirVoz(t, "", msg.ID); w.Code != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", w.Code)
	}
}
