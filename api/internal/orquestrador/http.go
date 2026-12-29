// Package orquestrador é o Caco: leva a pergunta da equipe ao agente da área e propõe ações em cartão (spec 057).
package orquestrador

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ErrNaoEncontrada vira 404: a proposta ou a memória não existe para quem pediu.
var ErrNaoEncontrada = errors.New("proposta não encontrada")

const tituloNaoEncontrada = "proposta não encontrada"

func recusarCorpo(w http.ResponseWriter, err error) {
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return
	}
	sessao.Problema(w, http.StatusBadRequest, "corpo inválido")
}

func responder(w http.ResponseWriter, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("orquestrador: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

// falhar loga o erro interno e responde 500 sem detalhe.
func falhar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	slog.ErrorContext(r.Context(), "orquestrador: "+onde, "erro", err)
	sessao.Problema(w, http.StatusInternalServerError, "erro interno")
}
