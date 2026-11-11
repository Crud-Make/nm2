package conversa

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpoMaxEtiquetas é o x-limites corpo-max do PUT /etiquetas.
const corpoMaxEtiquetas = 4096

// definirEtiquetas é o PUT /v1/conversas/{id}/etiquetas: a lista inteira, já normalizada na resposta.
func (m *Modulo) definirEtiquetas(w http.ResponseWriter, r *http.Request) {
	id, ok := conversaDaRota(w, r)
	if !ok {
		return
	}
	var corpo struct {
		Etiquetas *[]string `json:"etiquetas"`
	}
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, corpoMaxEtiquetas)).Decode(&corpo)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return
	}
	if err != nil || corpo.Etiquetas == nil {
		sessao.Problema(w, http.StatusBadRequest, "etiquetas invalidas")
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	etiquetas, err := DefinirEtiquetas(r.Context(), m.pool, tenant, id, *corpo.Etiquetas)
	switch {
	case errors.Is(err, ErrEtiquetasInvalidas):
		sessao.Problema(w, http.StatusBadRequest, "etiquetas invalidas")
	case errors.Is(err, ErrNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "conversa nao encontrada")
	case err != nil:
		falhar(w, r, "definir etiquetas", err)
	default:
		responder(w, http.StatusOK, map[string][]string{"etiquetas": etiquetas})
	}
}

// etiquetasEmUso é o GET /v1/etiquetas: o que o seletor do filtro oferece.
func (m *Modulo) etiquetasEmUso(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	etiquetas, err := ListarEtiquetasEmUso(r.Context(), m.pool, tenant)
	if err != nil {
		falhar(w, r, "etiquetas em uso", err)
		return
	}
	responder(w, http.StatusOK, map[string][]string{"itens": etiquetas})
}
