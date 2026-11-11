package bi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpoMaxLeitura é o corpo-max do contrato: só {"inicio"}.
const corpoMaxLeitura = 256

// leiturasPorMinuto é o x-limites da leitura: por sessão e também por escritório, porque cada uma custa IA.
const leiturasPorMinuto = 10

// Rotas entrega a aba "A semana" (spec 039-A), com sessão, papel atendente e os limites do contrato.
func (m *Modulo) Rotas(v sessao.Validador) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	porTenant := limite.Novo(leiturasPorMinuto, time.Minute)
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/bi/semanas", Handler: proteger(60, m.semanasHTTP)},
		{Metodo: http.MethodGet, Caminho: "/v1/bi/semana", Handler: proteger(60, m.semanaHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/bi/semana/leitura", Handler: limitarCorpo(proteger(leiturasPorMinuto, m.lerHTTP(porTenant)))},
		{Metodo: http.MethodGet, Caminho: "/v1/bi/pos-venda", Handler: proteger(60, m.posVendaHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/bi/pos-venda/contatos", Handler: limitarContato(proteger(30, m.registrarContatoHTTP))},
	}
}

func (m *Modulo) semanasHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	semanas, err := m.Semanas(r.Context(), tenant)
	if err != nil {
		falhar(w, r, "semanas com movimento", err)
		return
	}
	responder(w, semanas)
}

func (m *Modulo) semanaHTTP(w http.ResponseWriter, r *http.Request) {
	s, err := SemanaDe(r.URL.Query().Get("inicio"))
	if err != nil {
		sessao.Problema(w, http.StatusUnprocessableEntity, "A semana começa numa segunda-feira")
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	rel, err := m.RelatorioDaSemana(r.Context(), tenant, s)
	if err != nil {
		falhar(w, r, "relatório da semana", err)
		return
	}
	// Evento de medição da spec 039 (Valor e medição): sem dado pessoal.
	slog.InfoContext(r.Context(), "bi_semana_aberta", "tenant_id", tenant.String(), "semana", s.Data())
	responder(w, rel)
}

func (m *Modulo) lerHTTP(porTenant *limite.Contador) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var corpo struct {
			Inicio string `json:"inicio"`
		}
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&corpo); err != nil {
			recusarCorpo(w, err)
			return
		}
		s, err := SemanaDe(corpo.Inicio)
		if err != nil {
			sessao.Problema(w, http.StatusUnprocessableEntity, "A semana começa numa segunda-feira")
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		if esgotado, espera := porTenant.Tentar(tenant.String()); esgotado {
			sessao.Recusar(w, espera)
			return
		}
		res, err := m.LerSemana(r.Context(), tenant, s)
		if err != nil {
			falhar(w, r, "ler a semana", err)
			return
		}
		responder(w, res)
	}
}

// limitarCorpo recusa com 413 o corpo grande antes da sessão; o sem Content-Length para na leitura.
func limitarCorpo(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > corpoMaxLeitura {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, corpoMaxLeitura)
		h(w, r)
	}
}

func recusarCorpo(w http.ResponseWriter, err error) {
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return
	}
	sessao.Problema(w, http.StatusBadRequest, "Corpo inválido")
}

func responder(w http.ResponseWriter, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("bi: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

func falhar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	slog.ErrorContext(r.Context(), "bi: "+onde, "erro", err)
	sessao.Problema(w, http.StatusInternalServerError, "erro interno")
}
