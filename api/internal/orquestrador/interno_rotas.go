package orquestrador

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// corpoMaxAceite é o corpo-max do aceitar no contrato.
const corpoMaxAceite = 2048

// Rotas entrega o cartão do agente da equipe (spec 057): só quem pediu vê e decide.
func (n *Interno) Rotas(v sessao.Validador) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	const base = "/v1/agente-interno/propostas/{id}"
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: base, Handler: proteger(120, n.verHTTP)},
		{Metodo: http.MethodPost, Caminho: base + "/aceitar", Handler: sessao.LimitarCorpo(corpoMaxAceite, proteger(30, n.aceitarHTTP))},
		{Metodo: http.MethodPost, Caminho: base + "/recusar", Handler: proteger(30, n.recusarHTTP)},
	}
}

func (n *Interno) verHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaProposta(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	p, err := n.VerProposta(r.Context(), quem, id)
	responderInterna(w, r, p, err)
}

func (n *Interno) aceitarHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaProposta(w, r)
	if !ok {
		return
	}
	var c Complemento
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil && !errors.Is(err, io.EOF) {
		recusarCorpo(w, err)
		return
	}
	if c.Descricao != nil && (*c.Descricao == "" || len([]rune(*c.Descricao)) > 500) {
		sessao.Problema(w, http.StatusBadRequest, "descrição deve ter de 1 a 500 caracteres")
		return
	}
	var resp pgtype.UUID
	if c.ResponsavelID != nil && resp.Scan(*c.ResponsavelID) != nil {
		sessao.Problema(w, http.StatusBadRequest, "responsavelId inválido")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	a, err := n.AceitarProposta(r.Context(), quem, id, c)
	responderInterna(w, r, a, err)
}

func (n *Interno) recusarHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaProposta(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	p, err := n.RecusarProposta(r.Context(), quem, id)
	responderInterna(w, r, p, err)
}

func idDaProposta(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrada)
		return id, false
	}
	return id, true
}

func responderInterna(w http.ResponseWriter, r *http.Request, corpo any, err error) {
	if vinculo, ok := errors.AsType[*tarefa.ErrVinculo](err); ok {
		sessao.Problema(w, http.StatusUnprocessableEntity, vinculo.Titulo)
		return
	}
	if regra, ok := errors.AsType[*tarefa.ErrRegraClickNM](err); ok {
		tarefa.ProblemaRegra(w, regra)
		return
	}
	if nf, ok := errors.AsType[*naoFeita](err); ok {
		sessao.Problema(w, http.StatusUnprocessableEntity, nf.motivo)
		return
	}
	switch {
	case negada(err):
		sessao.Problema(w, http.StatusForbidden, tituloSemPermissao)
	case errors.Is(err, ErrNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrada)
	case errors.Is(err, ErrCacoSuspenso):
		sessao.Problema(w, http.StatusConflict, "Caco suspenso")
	case errors.Is(err, ErrPropostaMudou):
		sessao.Problema(w, http.StatusConflict, "Proposta mudou")
	case errors.Is(err, ErrPropostaFechada):
		sessao.Problema(w, http.StatusConflict, "a proposta já foi decidida ou expirou")
	case errors.Is(err, ErrFaltaDado):
		sessao.Problema(w, http.StatusUnprocessableEntity, "complete o que falta no cartão para criar a tarefa")
	case err != nil:
		falhar(w, r, "agente interno", err)
	default:
		responder(w, corpo)
	}
}
