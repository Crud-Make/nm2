package aviso

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const corpoMaxMudar = 1024

// Rotas expõe a Central de avisos: lista, contagem do sino, resolver/reabrir e resolver todos.
func Rotas(v sessao.Validador, pool *pgxpool.Pool) []rota.Rota {
	proteger := func(porMinuto int, h func(http.ResponseWriter, *http.Request, *pgxpool.Pool)) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), func(w http.ResponseWriter, r *http.Request) {
			h(w, r, pool)
		})
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/avisos", Handler: proteger(120, listarHTTP)},
		{Metodo: http.MethodGet, Caminho: "/v1/avisos/contagem", Handler: proteger(240, contarHTTP)},
		{Metodo: http.MethodPatch, Caminho: "/v1/avisos/{id}", Handler: recusarGrande(proteger(120, mudarHTTP))},
		{Metodo: http.MethodPost, Caminho: "/v1/avisos/resolver-todos", Handler: proteger(20, resolverTodosHTTP)},
	}
}

// recusarGrande devolve 413 antes da sessão: ninguém gasta consulta de sessão com corpo que não serve.
func recusarGrande(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > corpoMaxMudar {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		h(w, r)
	}
}

func listarHTTP(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool) {
	q := r.URL.Query()
	status := q.Get("status")
	limite, err := strconv.Atoi(q.Get("limite"))
	if q.Get("limite") == "" {
		limite, err = 50, nil
	}
	if err != nil || limite < 1 || limite > 200 || (status != "" && status != "aberto" && status != "resolvido") {
		sessao.Problema(w, http.StatusBadRequest, "status ou limite invalido")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	itens, err := Listar(r.Context(), pool, quem, status == "resolvido", int32(limite)) //nolint:gosec // limite ≤ 200
	responder(w, r, map[string]any{"itens": itens}, err)
}

func contarHTTP(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool) {
	quem, _ := sessao.Ler(r.Context())
	n, err := Contar(r.Context(), pool, quem.TenantID)
	responder(w, r, map[string]any{"abertos": n}, err)
}

func mudarHTTP(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, "aviso nao encontrado")
		return
	}
	var corpo struct {
		Status string `json:"status"`
	}
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, corpoMaxMudar)).Decode(&corpo)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return
	}
	if err != nil || (corpo.Status != "aberto" && corpo.Status != "resolvido") {
		sessao.Problema(w, http.StatusBadRequest, "status deve ser aberto ou resolvido")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	a, err := Mudar(r.Context(), pool, quem, id, corpo.Status == "resolvido")
	switch {
	case errors.Is(err, ErrNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, "aviso nao encontrado")
	case errors.Is(err, ErrJaAberto):
		sessao.Problema(w, http.StatusConflict, "ja existe um aviso igual aberto")
	default:
		responder(w, r, a, err)
	}
}

func resolverTodosHTTP(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool) {
	quem, _ := sessao.Ler(r.Context())
	n, err := ResolverTodos(r.Context(), pool, quem)
	responder(w, r, map[string]any{"resolvidos": n}, err)
}

func responder(w http.ResponseWriter, r *http.Request, corpo any, err error) {
	if err != nil {
		slog.ErrorContext(r.Context(), "avisos", "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.WarnContext(r.Context(), "avisos: escrever resposta", "erro", err) // cliente que já foi embora
	}
}
