package automacao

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
const corpoMax = 32768

// Rotas devolve as rotas de admin das regras e da Atividade (limites do contrato).
func (m *Modulo) Rotas(v sessao.Validador) []rota.Rota {
	p := func(n int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Admin, limite.Novo(n, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/automacoes", Handler: p(30, m.listarHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/automacoes", Handler: limitarCorpo(p(30, m.criarHTTP))},
		{Metodo: http.MethodGet, Caminho: "/v1/automacoes/execucoes", Handler: p(60, m.execucoesHTTP)},
		{Metodo: http.MethodGet, Caminho: "/v1/automacoes/catalogo", Handler: p(30, m.catalogoHTTP)},
		{Metodo: http.MethodPatch, Caminho: "/v1/automacoes/{id}", Handler: limitarCorpo(p(30, m.alterarHTTP))},
		{Metodo: http.MethodDelete, Caminho: "/v1/automacoes/{id}", Handler: p(30, m.apagarHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/automacoes/{id}/ligar", Handler: p(30, m.ligarHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/automacoes/{id}/pausar", Handler: p(30, m.pausarHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/automacoes/{id}/duplicar", Handler: p(30, m.duplicarHTTP)},
	}
}

func responder(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("automacao: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

func falhar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	if errors.Is(err, ErrNaoEncontrada) {
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
		return
	}
	if invalida, ok := errors.AsType[*InvalidaError](err); ok {
		sessao.Problema(w, http.StatusUnprocessableEntity, invalida.Motivo)
		return
	}
	slog.ErrorContext(r.Context(), "automacao: "+onde, "erro", err)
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

// quem devolve o escritório e o usuário da sessão.
func quem(r *http.Request) (tenant, usuario pgtype.UUID) {
	id, _ := sessao.Ler(r.Context())
	return id.TenantID, id.UsuarioID
}

// idDaRota lê e confere o {id}; id que não é uuid é 404, como o de outro escritório.
func idDaRota(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if err := id.Scan(r.PathValue("id")); err != nil {
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
		return id, false
	}
	return id, true
}
