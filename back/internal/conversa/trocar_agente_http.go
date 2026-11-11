package conversa

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpoMaxTrocar é o x-limites corpo-max do POST /trocar-agente.
const corpoMaxTrocar = 1024

// trocarAgente é o POST /v1/conversas/{id}/trocar-agente: solta o agente; o roteador escolhe na próxima mensagem.
func (m *Modulo) trocarAgente(w http.ResponseWriter, r *http.Request) {
	id, ok := conversaDaRota(w, r)
	if !ok {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	if err := conferirConversa(r.Context(), db.New(m.pool), tenant, id); err != nil {
		m.responderConversa(w, r, Resumo{}, err) // de outro escritório: 404 antes de ler o corpo
		return
	}
	var corpo struct {
		Motivo string `json:"motivo"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, corpoMaxTrocar))
	dec.DisallowUnknownFields() // additionalProperties: false
	err := dec.Decode(&corpo)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return
	}
	if err != nil {
		sessao.Problema(w, http.StatusBadRequest, "motivo obrigatorio")
		return
	}
	err = TrocarAgente(r.Context(), m.pool, tenant, id, corpo.Motivo)
	switch {
	case errors.Is(err, ErrMotivoInvalido):
		sessao.Problema(w, http.StatusBadRequest, "motivo deve ter de 1 a 500 caracteres")
	case errors.Is(err, ErrNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "conversa nao encontrada")
	case err != nil:
		falhar(w, r, "trocar agente", err)
	default:
		w.WriteHeader(http.StatusOK)
	}
}
