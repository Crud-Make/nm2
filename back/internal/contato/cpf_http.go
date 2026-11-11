package contato

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpoMaxCPF é o x-limites corpo-max do PUT /v1/contatos/{id}/cpf.
const corpoMaxCPF = 256

// RotasCPF entrega o PUT /v1/contatos/{id}/cpf: a equipe grava o CPF do contato (spec 026, cenário 11).
func RotasCPF(v sessao.Validador, pool *pgxpool.Pool, k ChaveCPF) []rota.Rota {
	h := sessao.Proteger(v, sessao.Atendente, limite.Novo(30, time.Minute), func(w http.ResponseWriter, r *http.Request) {
		definirCPFHTTP(w, r, pool, k)
	})
	return []rota.Rota{{Metodo: http.MethodPut, Caminho: "/v1/contatos/{id}/cpf", Handler: limitarCorpo(corpoMaxCPF, h)}}
}

// limitarCorpo recusa com 413 o corpo grande antes da sessão.
func limitarCorpo(maximo int64, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > maximo {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		h(w, r)
	}
}

// definirCPFHTTP confere o contato antes de ler o corpo: o de outro escritório dá 404, nunca 400. O CPF não vai ao log.
func definirCPFHTTP(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool, k ChaveCPF) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, "contato nao encontrado")
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	if _, err := LerFicha(r.Context(), pool, tenant, id); err != nil {
		responderErroCPF(w, r, err)
		return
	}
	var corpo struct {
		CPF string `json:"cpf"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, corpoMaxCPF))
	dec.DisallowUnknownFields() // additionalProperties: false
	err := dec.Decode(&corpo)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return
	}
	if err != nil {
		sessao.Problema(w, http.StatusBadRequest, "cpf invalido")
		return
	}
	final, err := DefinirCPF(r.Context(), pool, k, tenant, id, corpo.CPF)
	if err != nil {
		responderErroCPF(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{"cpfFinal": final}); err != nil {
		slog.Warn("contatos: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

func responderErroCPF(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, "contato nao encontrado")
	case errors.Is(err, ErrCPFInvalido):
		sessao.Problema(w, http.StatusBadRequest, "cpf invalido: 11 digitos com os verificadores")
	case errors.Is(err, ErrSemChaveCPF):
		slog.ErrorContext(r.Context(), "contatos: CPF_CHAVE ausente")
		sessao.Problema(w, http.StatusServiceUnavailable, "cadastro de cpf desligado")
	default:
		slog.ErrorContext(r.Context(), "contatos: gravar cpf", "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
	}
}
