package funil

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpoMax é o corpo-max das escritas no contrato.
const corpoMax = 4096

const tituloContato = "Contato não encontrado no funil"

// errCorpoGrande vira 413: corpo sem Content-Length que passou do limite na leitura.
var errCorpoGrande = errors.New("corpo grande demais")

// Rotas entrega as etapas, o quadro, o mover de etapa (spec 036-A) e a triagem (036-B), com sessão, papel e limite por sessão.
func Rotas(v sessao.Validador, b Transacional, cancelar CancelarRetornos) []rota.Rota {
	proteger := func(papel sessao.Papel, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, papel, limite.Novo(120, time.Minute), h)
	}
	perder := func(h http.HandlerFunc) http.HandlerFunc { // spec 061: 60/min por sessão
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(60, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/etapas-funil", Handler: proteger(sessao.Atendente, etapasHTTP(b))},
		{Metodo: http.MethodPut, Caminho: "/v1/etapas-funil", Handler: limitarCorpo(corpoMax, proteger(sessao.Admin, ajustarEtapasHTTP(b)))},
		{Metodo: http.MethodPost, Caminho: "/v1/etapas-funil", Handler: limitarCorpo(corpoMax, proteger(sessao.Admin, criarEtapaHTTP(b)))},
		{Metodo: http.MethodPut, Caminho: "/v1/etapas-funil/ordem", Handler: limitarCorpo(corpoMax, proteger(sessao.Admin, ordenarEtapasHTTP(b)))},
		{Metodo: http.MethodPatch, Caminho: "/v1/etapas-funil/{id}", Handler: limitarCorpo(corpoMax, proteger(sessao.Admin, editarEtapaHTTP(b)))},
		{Metodo: http.MethodDelete, Caminho: "/v1/etapas-funil/{id}", Handler: proteger(sessao.Admin, apagarEtapaHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/funil", Handler: proteger(sessao.Atendente, quadroHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/contatos/{id}/etapa-funil", Handler: limitarCorpo(corpoMax, proteger(sessao.Atendente, moverHTTP(b)))},
		{Metodo: http.MethodGet, Caminho: "/v1/playbooks", Handler: proteger(sessao.Admin, listarPlaybooksHTTP(b))},
		{Metodo: http.MethodPut, Caminho: "/v1/playbooks/{etapaId}", Handler: limitarCorpo(corpoMaxPlaybook, proteger(sessao.Admin, salvarPlaybookHTTP(b)))},
		{Metodo: http.MethodDelete, Caminho: "/v1/playbooks/{etapaId}", Handler: proteger(sessao.Admin, apagarPlaybookHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/contatos/{id}/playbook", Handler: proteger(sessao.Atendente, playbookDoContatoHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/contatos/{id}/historico-etapas", Handler: proteger(sessao.Atendente, historicoEtapasHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/contatos/{id}/perda", Handler: limitarCorpo(corpoMaxPerda, perder(marcarPerdidoHTTP(b, cancelar)))},
		{Metodo: http.MethodDelete, Caminho: "/v1/contatos/{id}/perda", Handler: perder(reabrirHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/funil/triagem", Handler: proteger(sessao.Atendente, filaHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/contatos/{id}/triagem", Handler: limitarCorpo(corpoMax, proteger(sessao.Atendente, classificarHTTP(b)))},
		{Metodo: http.MethodPut, Caminho: "/v1/contatos/{id}/triagem/palpite", Handler: limitarCorpo(corpoMax, proteger(sessao.Atendente, palpiteHTTP(b)))},
	}
}

// limitarCorpo recusa com 413 o corpo grande antes da sessão; o sem Content-Length para na leitura (lerCorpo).
func limitarCorpo(teto int64, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > teto {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, teto)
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
	sessao.Problema(w, http.StatusBadRequest, "Dados do funil inválidos")
}

func responder(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("funil: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

// falhar responde ao erro do caso de uso: 404, 409 e 422 da regra; 500 sem detalhe no resto.
func falhar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	switch {
	case errors.Is(err, ErrContatoNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, tituloContato)
	case errors.Is(err, ErrEtapaMudou):
		sessao.Problema(w, http.StatusConflict, "Este contato já mudou de etapa")
	case errors.Is(err, ErrEtapaInvalida):
		sessao.Problema(w, http.StatusUnprocessableEntity, "Etapa inválida ou desligada")
	case errors.Is(err, ErrJaPerdido):
		sessao.Problema(w, http.StatusConflict, "Este lead já está perdido")
	case errors.Is(err, ErrNaoPerdido):
		sessao.Problema(w, http.StatusConflict, "Este lead não está perdido")
	case errors.Is(err, ErrLeadPerdido):
		sessao.Problema(w, http.StatusConflict, "Lead perdido: reabra antes de mover")
	case errors.Is(err, ErrMotivoPerda):
		sessao.Problema(w, http.StatusUnprocessableEntity, "Informe o motivo da perda")
	case errors.Is(err, ErrMotivoLongo):
		sessao.Problema(w, http.StatusUnprocessableEntity, "Motivo acima de 500 caracteres")
	default:
		slog.ErrorContext(r.Context(), "funil: "+onde, "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
	}
}
