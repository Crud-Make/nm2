package meta

import (
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// RotasClickNMMetas entrega as metas do ClickNM (spec 055-H): pastas, metas, alvos e a atualização manual do alvo.
func RotasClickNMMetas(v sessao.Validador, b tarefa.Transacional, d tarefa.Donos) []rota.Rota {
	p := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	gerir := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Gestor, limite.Novo(porMinuto, time.Minute), h)
	}
	const pasta, meta, alvo = "/v1/clicknm/metas/pastas/{id}", "/v1/clicknm/metas/{id}", "/v1/clicknm/metas/alvos/{id}"
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/clicknm/metas/pastas", Handler: p(120, listarPastasMetasHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/clicknm/metas/pastas", Handler: tarefa.LimitarCorpo(tarefa.CorpoMaxEscrita, p(30, criarPastaMetasHTTP(b)))},
		{Metodo: http.MethodPatch, Caminho: pasta, Handler: tarefa.LimitarCorpo(tarefa.CorpoMaxEscrita, gerir(60, editarPastaMetasHTTP(b)))},
		{Metodo: http.MethodDelete, Caminho: pasta, Handler: gerir(30, apagarPastaMetasHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/clicknm/metas", Handler: p(120, listarMetasHTTP(b, d))},
		{Metodo: http.MethodPost, Caminho: "/v1/clicknm/metas", Handler: tarefa.LimitarCorpo(corpoMaxMeta, p(30, criarMetaHTTP(b, d)))},
		{Metodo: http.MethodGet, Caminho: meta, Handler: p(120, verMetaHTTP(b, d))},
		{Metodo: http.MethodPatch, Caminho: meta, Handler: tarefa.LimitarCorpo(corpoMaxMeta, p(60, editarMetaHTTP(b, d)))},
		{Metodo: http.MethodDelete, Caminho: meta, Handler: p(30, apagarMetaHTTP(b))},
		{Metodo: http.MethodPost, Caminho: meta + "/alvos", Handler: tarefa.LimitarCorpo(corpoMaxAlvoMeta, p(30, criarAlvoMetaHTTP(b)))},
		{Metodo: http.MethodPatch, Caminho: alvo, Handler: tarefa.LimitarCorpo(corpoMaxAlvoMeta, p(60, editarAlvoMetaHTTP(b)))},
		{Metodo: http.MethodDelete, Caminho: alvo, Handler: p(30, apagarAlvoMetaHTTP(b))},
		{Metodo: http.MethodPost, Caminho: alvo + "/atualizar", Handler: tarefa.LimitarCorpo(tarefa.CorpoMaxEscrita, p(60, atualizarAlvoMetaHTTP(b)))},
	}
}

// idMetaDoCaminho lê o {id}; inválido é 404 com o título do recurso, como o inexistente.
func idMetaDoCaminho(w http.ResponseWriter, r *http.Request, titulo string) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, titulo)
		return id, false
	}
	return id, true
}

// falharMeta responde aos erros das metas e cai no tarefa.FalharClickNM no resto.
func falharMeta(w http.ResponseWriter, r *http.Request, onde string, err error) {
	switch {
	case errors.Is(err, ErrMetaNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, tituloMetaSumiu)
	case errors.Is(err, ErrAlvoNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, tituloAlvoSumiu)
	case errors.Is(err, ErrPastaMetaSumiu):
		sessao.Problema(w, http.StatusNotFound, tituloPastaSumiu)
	case errors.Is(err, ErrSoDonoDaMeta):
		sessao.Problema(w, http.StatusForbidden, tituloSoDonoDaMeta)
	case errors.Is(err, errCorpoVazioMeta):
		sessao.Problema(w, http.StatusBadRequest, "Dados inválidos")
	default:
		tarefa.FalharClickNM(w, r, onde, err)
	}
}

// responderMeta responde o corpo com o status, ou o erro pelo falharMeta.
func responderMeta(w http.ResponseWriter, r *http.Request, onde string, status int, corpo any, err error) {
	if err != nil {
		falharMeta(w, r, onde, err)
		return
	}
	if corpo == nil {
		w.WriteHeader(status)
		return
	}
	tarefa.Responder(w, status, corpo)
}
