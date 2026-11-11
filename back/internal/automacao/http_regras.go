package automacao

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/automacao/acao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

type regraJSON struct {
	ID            string         `json:"id"`
	Nome          string         `json:"nome"`
	Gatilho       string         `json:"gatilho"`
	ConfigGatilho ConfigGatilho  `json:"configGatilho"`
	AlvoTipo      string         `json:"alvoTipo"`
	Escopo        Escopo         `json:"escopo"`
	Condicoes     []ItemCondicao `json:"condicoes"`
	Acoes         []acao.Config  `json:"acoes"`
	Ativa         bool           `json:"ativa"`
	AlteradaPor   string         `json:"alteradaPor,omitempty"`
	AlteradaEm    time.Time      `json:"alteradaEm"`
}

func paraJSON(r Regra) regraJSON {
	return regraJSON{
		ID: r.ID.String(), Nome: r.Nome, Gatilho: r.Gatilho, ConfigGatilho: r.ConfigGatilho, AlvoTipo: string(r.AlvoTipo),
		Escopo: r.Escopo, Condicoes: r.Condicoes, Acoes: r.Acoes, Ativa: r.Ativa, AlteradaPor: r.AlteradaPor, AlteradaEm: r.AlteradaEm,
	}
}

// ler decodifica a entrada; formato fora do contrato é 400, corpo grande 413.
func ler(w http.ResponseWriter, r *http.Request) (Entrada, bool) {
	var e Entrada
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, corpoMax)).Decode(&e)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return e, false
	}
	if err != nil || !formaValida(e) {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return e, false
	}
	return e, true
}

func (m *Modulo) listarHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, _ := quem(r)
	regras, err := m.Listar(r.Context(), tenant)
	if err != nil {
		falhar(w, r, "listar", err)
		return
	}
	itens := make([]regraJSON, len(regras))
	for i, g := range regras {
		itens[i] = paraJSON(g)
	}
	responder(w, http.StatusOK, map[string]any{"itens": itens})
}

func (m *Modulo) criarHTTP(w http.ResponseWriter, r *http.Request) {
	e, ok := ler(w, r)
	if !ok {
		return
	}
	tenant, usuario := quem(r)
	g, err := m.Criar(r.Context(), tenant, usuario, e)
	if err != nil {
		falhar(w, r, "criar", err)
		return
	}
	responder(w, http.StatusCreated, paraJSON(g))
}

func (m *Modulo) alterarHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	e, ok := ler(w, r)
	if !ok {
		return
	}
	tenant, usuario := quem(r)
	g, err := m.Alterar(r.Context(), tenant, usuario, id, e)
	if err != nil {
		falhar(w, r, "alterar", err)
		return
	}
	responder(w, http.StatusOK, paraJSON(g))
}

func (m *Modulo) apagarHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	tenant, _ := quem(r)
	if err := m.Apagar(r.Context(), tenant, id); err != nil {
		falhar(w, r, "apagar", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// acaoNaRegra é ligar, pausar ou duplicar: mesma forma, caso de uso diferente.
type acaoNaRegra func(ctx context.Context, tenantID, usuarioID, id pgtype.UUID) (Regra, error)

func (m *Modulo) naRegra(onde string, status int, f acaoNaRegra) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDaRota(w, r)
		if !ok {
			return
		}
		tenant, usuario := quem(r)
		g, err := f(r.Context(), tenant, usuario, id)
		if err != nil {
			falhar(w, r, onde, err)
			return
		}
		responder(w, status, paraJSON(g))
	}
}

func (m *Modulo) ligarHTTP(w http.ResponseWriter, r *http.Request) {
	m.naRegra("ligar", http.StatusOK, m.Ligar)(w, r)
}

func (m *Modulo) pausarHTTP(w http.ResponseWriter, r *http.Request) {
	m.naRegra("pausar", http.StatusOK, m.Pausar)(w, r)
}

func (m *Modulo) duplicarHTTP(w http.ResponseWriter, r *http.Request) {
	m.naRegra("duplicar", http.StatusCreated, m.Duplicar)(w, r)
}
