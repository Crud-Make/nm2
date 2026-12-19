// Package errosfront recebe o erro do navegador e o grava como linha de log (journalctl), sem banco.
package errosfront

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// erroFront é o corpo de POST /v1/erros-front.
type erroFront struct {
	Mensagem string `json:"mensagem"`
	Pilha    string `json:"pilha"`
	Rota     string `json:"rota"`
	Origem   string `json:"origem"`
	Versao   string `json:"versao"`
}

var origensErroFront = map[string]bool{"tela": true, "janela": true, "promessa": true, "voz": true}

// validar corta o que pode ser cortado e recusa o resto; a rota perde query e âncora (dado pessoal).
func (e *erroFront) validar() bool {
	e.Rota, _, _ = strings.Cut(e.Rota, "?")
	e.Rota, _, _ = strings.Cut(e.Rota, "#")
	if len(e.Pilha) > 4096 {
		e.Pilha = e.Pilha[:4096]
	}
	return e.Mensagem != "" && len(e.Mensagem) <= 1000 && origensErroFront[e.Origem] &&
		len(e.Rota) <= 300 && len(e.Versao) <= 100
}

// Rotas entrega POST /v1/erros-front, de qualquer atendente logado.
func Rotas(v sessao.Validador) []rota.Rota {
	return []rota.Rota{{Metodo: http.MethodPost, Caminho: "/v1/erros-front",
		Handler: sessao.LimitarCorpo(16<<10, sessao.Proteger(v, sessao.Atendente, limite.Novo(30, time.Minute), receber))}}
}

func receber(w http.ResponseWriter, r *http.Request) {
	var e erroFront
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&e); err != nil || !e.validar() {
		sessao.Problema(w, http.StatusBadRequest, "corpo invalido")
		return
	}
	id, _ := sessao.Ler(r.Context())
	slog.ErrorContext(r.Context(), "front.erro", "tenant_id", id.TenantID.String(), "usuario_id", id.UsuarioID.String(),
		"origem", e.Origem, "rota", e.Rota, "versao", e.Versao, "mensagem", e.Mensagem, "pilha", e.Pilha)
	w.WriteHeader(http.StatusNoContent)
}
