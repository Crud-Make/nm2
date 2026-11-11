package minutas

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Corpo máximo das rotas do roteiro, como no x-limites do contrato.
const (
	corpoMaxRoteiro  = 64 << 10
	corpoMaxAprovar  = 256
	msgVersaoRoteiro = "versao invalida"
)

func (m *Modulo) verRoteiroHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	ro, err := m.VerRoteiro(r.Context(), quemDe(r), id)
	if err != nil {
		responderErro(w, r, "ver roteiro", err)
		return
	}
	responder(w, http.StatusOK, ro)
}

func (m *Modulo) editarRoteiroHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := m.minutaVisivel(w, r)
	if !ok {
		return
	}
	var c struct {
		Versao int32         `json:"versao"`
		Itens  []ItemRoteiro `json:"itens"`
	}
	if !lerJSON(w, r, &c) {
		return
	}
	if c.Versao < 1 {
		sessao.Problema(w, http.StatusBadRequest, msgVersaoRoteiro)
		return
	}
	ro, err := m.EditarRoteiro(r.Context(), quemDe(r), id, c.Versao, c.Itens)
	if errors.Is(err, ErrRoteiroInvalido) {
		sessao.Problema(w, http.StatusUnprocessableEntity, "itens do roteiro fora do limite")
		return
	}
	if err != nil {
		responderErro(w, r, "editar roteiro", err)
		return
	}
	responder(w, http.StatusOK, ro)
}

func (m *Modulo) aprovarRoteiroHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := m.minutaVisivel(w, r)
	if !ok {
		return
	}
	var c struct {
		Versao int32 `json:"versao"`
	}
	if !lerJSON(w, r, &c) {
		return
	}
	if c.Versao < 1 {
		sessao.Problema(w, http.StatusBadRequest, msgVersaoRoteiro)
		return
	}
	mi, err := m.AprovarRoteiro(r.Context(), quemDe(r), id, c.Versao)
	if err != nil {
		responderErro(w, r, "aprovar roteiro", err)
		return
	}
	responder(w, http.StatusOK, mi)
}

// minutaVisivel lê o {id} e responde 404 antes de ler o corpo quando a minuta é de outro tenant ou sigilosa alheia.
func (m *Modulo) minutaVisivel(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	id, ok := idDaRota(w, r)
	if !ok {
		return id, false
	}
	if _, err := m.acharDocumento(r.Context(), quemDe(r), id); err != nil {
		responderErro(w, r, "achar minuta do roteiro", err)
		return id, false
	}
	return id, true
}
