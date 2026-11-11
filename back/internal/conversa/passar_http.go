package conversa

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpoMaxPassar é o x-limites corpo-max do POST /passar.
const corpoMaxPassar = 2048

// passar é o POST /v1/conversas/{id}/passar: a conversa sai da IA para "Precisa de você" com o motivo.
func (m *Modulo) passar(w http.ResponseWriter, r *http.Request) {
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
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, corpoMaxPassar))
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
	c, err := Passar(r.Context(), m.pool, tenant, id, corpo.Motivo, m.aoPassar)
	switch {
	case errors.Is(err, ErrMotivoInvalido):
		sessao.Problema(w, http.StatusBadRequest, "motivo deve ter de 1 a 300 caracteres")
	case errors.Is(err, ErrNaoEstaComIA):
		sessao.Problema(w, http.StatusConflict, "a conversa nao esta com o atendimento automatico")
	default:
		m.responderConversa(w, r, c, err)
	}
}
