package minutas

import (
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpoMaxDecisao é o corpo das decisões e do conferir, como no x-limites do contrato.
const corpoMaxDecisao = 1 << 10

// rotasEditor são as rotas do chat do documento e das citações (spec 056, itens 22 e 23).
func (m *Modulo) rotasEditor(v sessao.Validador) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/minutas/{id}/alteracoes", Handler: proteger(120, m.listarAlteracoesHTTP)},
		{Metodo: http.MethodPut, Caminho: "/v1/minutas/{id}/alteracoes/{aid}", Handler: limitarCorpo(corpoMaxDecisao, proteger(60, m.decidirAlteracaoHTTP))},
		{Metodo: http.MethodPost, Caminho: "/v1/minutas/{id}/alteracoes/decidir-todas", Handler: limitarCorpo(corpoMaxDecisao, proteger(30, m.decidirTodasHTTP))},
		{Metodo: http.MethodGet, Caminho: "/v1/minutas/{id}/citacoes", Handler: proteger(120, m.listarCitacoesHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/minutas/{id}/citacoes/conferir", Handler: limitarCorpo(corpoMaxDecisao, proteger(10, m.conferirCitacoesHTTP))},
	}
}

func (m *Modulo) listarAlteracoesHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	itens, err := m.ListarAlteracoes(r.Context(), quemDe(r), id)
	if err != nil {
		responderErro(w, r, "listar alterações", err)
		return
	}
	responder(w, http.StatusOK, map[string]any{"itens": itens})
}

type corpoDecisao struct {
	Decisao string `json:"decisao"`
}

func (m *Modulo) decidirAlteracaoHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	var aid pgtype.UUID
	if aid.Scan(r.PathValue("aid")) != nil {
		sessao.Problema(w, http.StatusNotFound, "alteracao nao encontrada")
		return
	}
	var c corpoDecisao
	if !lerJSON(w, r, &c) {
		return
	}
	a, versao, err := m.DecidirAlteracao(r.Context(), quemDe(r), id, aid, c.Decisao)
	if err != nil {
		responderErroEditor(w, r, "decidir alteração", err, http.StatusUnprocessableEntity)
		return
	}
	responder(w, http.StatusOK, map[string]any{"alteracao": a, "versaoAtual": versao})
}

func (m *Modulo) decidirTodasHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	var c corpoDecisao
	if !lerJSON(w, r, &c) {
		return
	}
	n, versao, err := m.DecidirTodas(r.Context(), quemDe(r), id, c.Decisao)
	if err != nil {
		responderErroEditor(w, r, "decidir todas", err, http.StatusBadRequest)
		return
	}
	responder(w, http.StatusOK, map[string]any{"decididas": n, "versaoAtual": versao})
}

func (m *Modulo) listarCitacoesHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	c, err := m.ListarCitacoes(r.Context(), quemDe(r), id)
	if err != nil {
		responderErro(w, r, "listar citações", err)
		return
	}
	responder(w, http.StatusOK, c)
}

func (m *Modulo) conferirCitacoesHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	var c struct {
		VersaoBase int32 `json:"versaoBase"`
	}
	if !lerJSON(w, r, &c) {
		return
	}
	if c.VersaoBase < 1 {
		sessao.Problema(w, http.StatusBadRequest, "versaoBase invalida")
		return
	}
	cs, err := m.ConferirCitacoes(r.Context(), quemDe(r), id, c.VersaoBase)
	if err != nil {
		responderErro(w, r, "conferir citações", err)
		return
	}
	responder(w, http.StatusOK, map[string]any{"versaoAtual": cs.Versao, "itens": cs.Itens})
}

// responderErroEditor traduz os erros das decisões; a decisão inválida sai com o status da rota.
func responderErroEditor(w http.ResponseWriter, r *http.Request, onde string, err error, statusInvalida int) {
	switch {
	case errors.Is(err, ErrDecisaoInvalida):
		sessao.Problema(w, statusInvalida, "decisao invalida")
	case errors.Is(err, ErrAlteracaoVencida):
		sessao.Problema(w, http.StatusConflict, "a minuta mudou depois da proposta; a alteracao venceu")
	case errors.Is(err, ErrAlteracaoDecidida):
		sessao.Problema(w, http.StatusConflict, "a alteracao ja foi decidida")
	default:
		responderErro(w, r, onde, err)
	}
}
