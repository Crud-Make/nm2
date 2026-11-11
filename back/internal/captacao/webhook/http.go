package webhook

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpoMax é o corpo-max do contrato em criar e alterar.
const corpoMax = 4096

// Rotas devolve as rotas de admin dos destinos e das entregas (limites do contrato).
func (m *Modulo) Rotas(v sessao.Validador) []rota.Rota {
	p := func(n int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Admin, limite.Novo(n, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/destinos-webhook", Handler: p(30, m.listarHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/destinos-webhook", Handler: limitarCorpo(p(30, m.criarHTTP))},
		{Metodo: http.MethodPatch, Caminho: "/v1/destinos-webhook/{id}", Handler: limitarCorpo(p(30, m.alterarHTTP))},
		{Metodo: http.MethodDelete, Caminho: "/v1/destinos-webhook/{id}", Handler: p(30, m.apagarHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/destinos-webhook/{id}/testar", Handler: p(10, m.testarHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/destinos-webhook/{id}/segredo", Handler: p(30, m.trocarSegredoHTTP)},
		{Metodo: http.MethodGet, Caminho: "/v1/destinos-webhook/{id}/entregas", Handler: p(30, m.entregasHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/entregas-webhook/{id}/reenviar", Handler: p(30, m.reenviarHTTP)},
	}
}

func responder(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("webhook: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

func falhar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	if errors.Is(err, ErrNaoEncontrado) {
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
		return
	}
	if recusa, ok := errors.AsType[*URLRecusadaError](err); ok {
		sessao.Problema(w, http.StatusUnprocessableEntity, recusa.Motivo)
		return
	}
	slog.ErrorContext(r.Context(), "webhook: "+onde, "erro", err)
	sessao.Problema(w, http.StatusInternalServerError, "erro interno")
}

// limitarCorpo dá 413 antes da sessão, como nos outros módulos.
func limitarCorpo(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > corpoMax {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		h(w, r)
	}
}

// idDaRota lê e confere o {id}; devolve também o tenant da sessão.
func idDaRota(w http.ResponseWriter, r *http.Request) (tenant, id pgtype.UUID, ok bool) {
	tenant, _ = sessao.TenantID(r.Context())
	if err := id.Scan(r.PathValue("id")); err != nil {
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
		return tenant, id, false
	}
	return tenant, id, true
}
