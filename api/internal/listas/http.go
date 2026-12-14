package listas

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

// Rotas entrega as rotas das listas: ler para qualquer atendente (as telas usam), mudar só o admin.
func Rotas(v sessao.Validador, b Banco) []rota.Rota {
	p := func(papel sessao.Papel, n int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, papel, limite.Novo(n, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/listas/{tipo}", Handler: p(sessao.Atendente, 60, func(w http.ResponseWriter, r *http.Request) {
			l, err := Listar(r.Context(), b, tenant(r), r.PathValue("tipo"))
			responder(w, r, http.StatusOK, l, err)
		})},
		{Metodo: http.MethodPost, Caminho: "/v1/listas/{tipo}", Handler: corpoAntes(32768, p(sessao.Admin, 30, func(w http.ResponseWriter, r *http.Request) {
			var e struct {
				Rotulo string `json:"rotulo"`
			}
			if !lerCorpo(w, r, &e) {
				return
			}
			o, err := Criar(r.Context(), b, tenant(r), r.PathValue("tipo"), e.Rotulo)
			responder(w, r, http.StatusCreated, o, err)
		}))},
		{Metodo: http.MethodPut, Caminho: "/v1/listas/{tipo}/ordem", Handler: corpoAntes(32768, p(sessao.Admin, 30, func(w http.ResponseWriter, r *http.Request) {
			var e struct {
				IDs []pgtype.UUID `json:"ids"`
			}
			if !lerCorpo(w, r, &e) {
				return
			}
			responder(w, r, http.StatusNoContent, nil, Ordenar(r.Context(), b, tenant(r), r.PathValue("tipo"), e.IDs))
		}))},
		{Metodo: http.MethodPatch, Caminho: "/v1/listas/opcoes/{id}", Handler: corpoAntes(32768, p(sessao.Admin, 60, ajustarHTTP(b)))},
	}
}

func ajustarHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var a Ajuste
		if !lerCorpo(w, r, &a) {
			return
		}
		var id pgtype.UUID
		if id.Scan(r.PathValue("id")) != nil {
			sessao.Problema(w, http.StatusNotFound, "Não encontrado")
			return
		}
		o, err := Ajustar(r.Context(), b, tenant(r), id, a)
		responder(w, r, http.StatusOK, o, err)
	}
}

func tenant(r *http.Request) pgtype.UUID {
	quem, _ := sessao.Ler(r.Context())
	return quem.TenantID
}

func lerCorpo(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32768))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		var grande *http.MaxBytesError
		if errors.As(err, &grande) {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "Corpo grande demais")
		} else {
			sessao.Problema(w, http.StatusBadRequest, "Corpo inválido")
		}
		return false
	}
	return true
}

func responder(w http.ResponseWriter, r *http.Request, status int, v any, err error) {
	switch {
	case errors.Is(err, ErrNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, "Não encontrado")
		return
	case errors.Is(err, ErrInvalido):
		sessao.Problema(w, http.StatusBadRequest, "Dados inválidos")
		return
	case errors.Is(err, ErrDuplicada):
		sessao.Problema(w, http.StatusConflict, "Já existe uma opção com esse nome")
		return
	case err != nil:
		slog.ErrorContext(r.Context(), "listas", "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "Erro interno")
		return
	}
	if status == http.StatusNoContent {
		w.WriteHeader(status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.WarnContext(r.Context(), "listas: escrever resposta", "erro", err)
	}
}

// corpoAntes dá 413 antes da sessão quando o Content-Length já passa do corpo-max do contrato.
func corpoAntes(maximo int64, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > maximo {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "Corpo grande demais")
			return
		}
		h(w, r)
	}
}
