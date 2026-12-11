package minutas

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpoMaxTese é o x-limites do POST e do PUT de /v1/teses-minuta.
const corpoMaxTese = 64 << 10

func idTese(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if err := id.Scan(r.PathValue("id")); err != nil {
		sessao.Problema(w, http.StatusNotFound, "tese nao encontrada")
		return id, false
	}
	return id, true
}

func (m *Modulo) listarTesesHTTP(w http.ResponseWriter, r *http.Request) {
	f := FiltroTeses{Area: r.URL.Query().Get("area"), Busca: r.URL.Query().Get("q")}
	itens, err := m.ListarTeses(r.Context(), quemPromptDe(r), f)
	if err != nil {
		responderErro(w, r, "listar teses", err)
		return
	}
	responder(w, http.StatusOK, map[string]any{"itens": itens})
}

func (m *Modulo) criarTeseHTTP(w http.ResponseWriter, r *http.Request) {
	var e EntradaTese
	if !lerJSON(w, r, &e) {
		return
	}
	t, err := m.CriarTese(r.Context(), quemPromptDe(r), e)
	responderTese(w, r, http.StatusCreated, t, err)
}

func (m *Modulo) editarTeseHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idTese(w, r)
	if !ok {
		return
	}
	var e EntradaTese
	if !lerJSON(w, r, &e) {
		return
	}
	t, err := m.EditarTese(r.Context(), quemPromptDe(r), id, e)
	responderTese(w, r, http.StatusOK, t, err)
}

func (m *Modulo) apagarTeseHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idTese(w, r)
	if !ok {
		return
	}
	if err := m.ApagarTese(r.Context(), quemPromptDe(r), id); err != nil {
		responderTese(w, r, 0, TeseMinuta{}, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func responderTese(w http.ResponseWriter, r *http.Request, status int, t TeseMinuta, err error) {
	switch {
	case err == nil:
		responder(w, status, t)
	case errors.Is(err, ErrTeseNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "tese nao encontrada")
	case errors.Is(err, ErrTeseSemPermissao):
		sessao.Problema(w, http.StatusForbidden, "so o autor, ou o gestor")
	case errors.Is(err, ErrTeseInvalida):
		sessao.Problema(w, http.StatusUnprocessableEntity, "titulo, area, texto ou fundamentos fora do limite")
	default:
		responderErro(w, r, "tese", err)
	}
}
