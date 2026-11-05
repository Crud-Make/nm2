package tarefa

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpo-max das escritas no contrato.
const (
	corpoMaxEscrita = 4096
	corpoMaxStatus  = 1024
)

// errCorpoGrande vira 413: corpo sem Content-Length que passou do limite na leitura.
var errCorpoGrande = errors.New("corpo grande demais")

// Rotas entrega as tarefas e as observações (spec 045-A), com sessão, papel e o limite por sessão do contrato.
func Rotas(v sessao.Validador, b Transacional, d Donos) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/tarefas", Handler: proteger(120, listarHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/tarefas", Handler: limitarCorpo(corpoMaxEscrita, proteger(30, criarHTTP(b, d)))},
		{Metodo: http.MethodGet, Caminho: "/v1/tarefas/{id}", Handler: proteger(120, verHTTP(b))},
		{Metodo: http.MethodPatch, Caminho: "/v1/tarefas/{id}", Handler: limitarCorpo(corpoMaxEscrita, proteger(30, editarHTTP(b, d)))},
		{Metodo: http.MethodDelete, Caminho: "/v1/tarefas/{id}", Handler: proteger(30, apagarHTTP(b))},
		{Metodo: http.MethodPut, Caminho: "/v1/tarefas/{id}/status", Handler: limitarCorpo(corpoMaxStatus, proteger(30, statusHTTP(b)))},
		{Metodo: http.MethodGet, Caminho: "/v1/agenda/numeros", Handler: proteger(120, numerosHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/tarefas/{id}/observacoes", Handler: proteger(120, listarObservacoesHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/tarefas/{id}/observacoes", Handler: limitarCorpo(corpoMaxEscrita, proteger(30, criarObservacaoHTTP(b)))},
	}
}

// limitarCorpo recusa com 413 o corpo grande antes da sessão; o sem Content-Length para na leitura (lerCorpo).
func limitarCorpo(maximo int64, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > maximo {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maximo)
		h(w, r)
	}
}

// lerCorpo decodifica o JSON recusando campo fora do contrato (additionalProperties: false).
func lerCorpo(r *http.Request, destino any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(destino)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		return errCorpoGrande
	}
	return err
}

// recusarCorpo responde 413 ao corpo que passou do limite e 400 ao resto.
func recusarCorpo(w http.ResponseWriter, err error) {
	if errors.Is(err, errCorpoGrande) {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return
	}
	sessao.Problema(w, http.StatusBadRequest, "Dados da tarefa inválidos")
}

// idDoCaminho lê o {id}; inválido é tratado como inexistente (404).
func idDoCaminho(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrada)
		return id, false
	}
	return id, true
}

// tarefaDoCaminho lê o {id} e confere que a tarefa é do tenant antes de ler o corpo: a do B é 404, nunca 400.
func tarefaDoCaminho(w http.ResponseWriter, r *http.Request, b Banco) (pgtype.UUID, bool) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return id, false
	}
	tenant, _ := sessao.TenantID(r.Context())
	if _, err := Ver(r.Context(), b, tenant, id); err != nil {
		falhar(w, r, "ver tarefa", err)
		return id, false
	}
	return id, true
}

func responder(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("tarefa: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

// falhar responde ao erro do caso de uso: 404 com o título do vínculo, 422 de regra, 500 sem detalhe no resto.
func falhar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	if v, ok := errors.AsType[*ErrVinculo](err); ok {
		sessao.Problema(w, http.StatusNotFound, v.Titulo)
		return
	}
	if errors.Is(err, ErrNaoEncontrada) {
		sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrada)
		return
	}
	slog.ErrorContext(r.Context(), "tarefa: "+onde, "erro", err)
	sessao.Problema(w, http.StatusInternalServerError, "erro interno")
}
