package whatsapp

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/conversa"
)

// Spec 005, item 13: resposta sem id ou ilegível não diz se a Meta aceitou; arquivo que não subiu não chegou a ser enviado.
func TestEnviar_RespostaSemConfirmacao(t *testing.T) {
	e, _, pool := novoEnvio(t)
	esc := novoEscritorio(t, pool, e, true)
	texto := conversa.Envio{Para: "5511999990001", Texto: "oi"}
	arquivo := conversa.Envio{Para: "5511999990001", Arquivo: &conversa.Arquivo{Dados: []byte("%PDF"), Mime: "application/pdf", Tipo: "documento"}}
	casos := []struct {
		nome, resposta string
		envio          conversa.Envio
		quero          error
	}{
		{"sem id", `{}`, texto, conversa.ErrSemConfirmacao},
		{"ilegível", `<html>`, texto, conversa.ErrSemConfirmacao},
		{"arquivo não subiu", `<html>`, arquivo, conversa.ErrNaoSaiu},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if _, err := io.WriteString(w, c.resposta); err != nil {
					t.Error(err)
				}
			}))
			t.Cleanup(srv.Close)
			e.http, e.base = srv.Client(), srv.URL
			if _, err := e.Enviar(t.Context(), esc.tenant, c.envio); !errors.Is(err, c.quero) {
				t.Errorf("erro = %v, quero %v", err, c.quero)
			}
		})
	}
}
