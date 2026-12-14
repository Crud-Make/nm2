package financeiro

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

// corpoMax é o corpo-max da criação no contrato (spec 038, x-limites: 16 KB).
const corpoMax = 16384

// errCorpoGrande vira 413: corpo sem Content-Length que passou do limite na leitura.
var errCorpoGrande = errors.New("corpo grande demais")

// Rotas entrega os honorários e as parcelas (spec 038-A), o painel (038-B), metas e PIX (038-C) e os recebimentos (038-E), com sessão, papel e o limite por sessão do contrato.
func Rotas(v sessao.Validador, b Transacional) []rota.Rota {
	proteger := func(papel sessao.Papel, porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, papel, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/honorarios", Handler: proteger(sessao.Atendente, 120, listarHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/honorarios", Handler: limitarCorpo(proteger(sessao.Atendente, 30, criarHTTP(b)))},
		{Metodo: http.MethodPost, Caminho: "/v1/honorarios/{id}/cancelar", Handler: proteger(sessao.Admin, 30, cancelarHonorarioHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/parcelas/{id}/baixar", Handler: proteger(sessao.Atendente, 30, baixarHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/parcelas/{id}/reabrir", Handler: proteger(sessao.Atendente, 30, reabrirHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/parcelas/{id}/cancelar", Handler: proteger(sessao.Admin, 30, cancelarParcelaHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/financeiro/painel", Handler: proteger(sessao.Atendente, 120, painelHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/financeiro/notas-fiscais", Handler: proteger(sessao.Atendente, 120, notasDoMesHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/parcelas", Handler: proteger(sessao.Atendente, 120, recebiveisHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/parcelas/pdf", Handler: proteger(sessao.Atendente, 30, recebiveisPDFHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/recebimentos", Handler: proteger(sessao.Atendente, 120, listarRecebimentosHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/recebimentos", Handler: limitarCorpo(proteger(sessao.Atendente, 30, criarRecebimentoHTTP(b)))},
		{Metodo: http.MethodGet, Caminho: "/v1/metas-financeiras", Handler: proteger(sessao.Atendente, 120, listarMetasHTTP(b))},
		{Metodo: http.MethodPut, Caminho: "/v1/metas-financeiras", Handler: limitarCorpo(proteger(sessao.Admin, 30, salvarMetaHTTP(b)))},
		{Metodo: http.MethodDelete, Caminho: "/v1/metas-financeiras/{id}", Handler: proteger(sessao.Admin, 30, apagarMetaHTTP(b))},
		{Metodo: http.MethodPatch, Caminho: "/v1/tarefas-meta/{id}", Handler: limitarCorpo(proteger(sessao.Atendente, 60, marcarTarefaHTTP(b)))},
		{Metodo: http.MethodGet, Caminho: "/v1/financeiro/config", Handler: proteger(sessao.Atendente, 120, verConfigHTTP(b))},
		{Metodo: http.MethodPut, Caminho: "/v1/financeiro/config", Handler: limitarCorpo(proteger(sessao.Admin, 30, salvarConfigHTTP(b)))},
		{Metodo: http.MethodPatch, Caminho: "/v1/recebimentos/{id}", Handler: limitarCorpo(proteger(sessao.Atendente, 30, mudarStatusRecebimentoHTTP(b)))},
	}
}

// limitarCorpo recusa com 413 o corpo grande antes da sessão; o sem Content-Length para na leitura (lerCorpo).
func limitarCorpo(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > corpoMax {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, corpoMax)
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
	sessao.Problema(w, http.StatusBadRequest, "Dados do honorário inválidos")
}

// idDoCaminho lê o {id}; inválido é tratado como inexistente (404).
func idDoCaminho(w http.ResponseWriter, r *http.Request, titulo string) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, titulo)
		return id, false
	}
	return id, true
}

func responder(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("financeiro: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

// falhar responde ao erro do caso de uso: 404 do inexistente, 409 da situação, 500 sem detalhe no resto.
func falhar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	if erroDa038C(w, err) {
		return
	}
	if s, ok := errors.AsType[*ErrSituacao](err); ok {
		sessao.Problema(w, http.StatusConflict, s.Titulo)
		return
	}
	if ref, ok := errors.AsType[*ErrReferencia](err); ok {
		sessao.Problema(w, http.StatusUnprocessableEntity, ref.Titulo)
		return
	}
	for alvo, titulo := range map[error]string{
		ErrHonorarioNaoEncontrado:   "Honorário não encontrado",
		ErrParcelaNaoEncontrada:     "Parcela não encontrada",
		ErrContatoNaoEncontrado:     "Contato não encontrado",
		ErrRecebimentoNaoEncontrado: "Recebimento não encontrado",
		ErrComprovanteNaoEncontrado: "Comprovante não encontrado",
	} {
		if errors.Is(err, alvo) {
			sessao.Problema(w, http.StatusNotFound, titulo)
			return
		}
	}
	slog.ErrorContext(r.Context(), "financeiro: "+onde, "erro", err)
	sessao.Problema(w, http.StatusInternalServerError, "erro interno")
}
