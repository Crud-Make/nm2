package agenda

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

const corpoMaxJSON = 1024

// Rotas devolve as rotas da agenda (spec 006) e do link de agendamento (spec 047), com sessão, papel mínimo e limite por sessão do x-limites.
func (m *Modulo) Rotas(v sessao.Validador) []rota.Rota {
	p := func(papel sessao.Papel, porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, papel, limite.Novo(porMinuto, time.Minute), h)
	}
	const (
		atendente = sessao.Atendente
		admin     = sessao.Admin
	)
	return append([]rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/agenda", Handler: p(atendente, 120, m.verAgenda)},
		{Metodo: http.MethodGet, Caminho: "/v1/agenda/google/conectar", Handler: p(admin, 10, m.conectar)},
		{Metodo: http.MethodGet, Caminho: "/v1/agenda/google/retorno", Handler: p(admin, 10, m.retorno)},
		{Metodo: http.MethodGet, Caminho: "/v1/agenda/calendarios", Handler: p(admin, 30, m.calendarios)},
		{Metodo: http.MethodPut, Caminho: "/v1/agenda/calendario", Handler: limitarCorpo(p(admin, 30, m.escolherCalendario))},
		{Metodo: http.MethodGet, Caminho: "/v1/agenda/disponibilidade/{id}", Handler: p(atendente, 120, m.verDisponibilidade)},
		{Metodo: http.MethodPut, Caminho: "/v1/agenda/disponibilidade/{id}", Handler: limitarCorpo(p(atendente, 30, m.salvarDisponibilidade))},
		{Metodo: http.MethodGet, Caminho: "/v1/agenda/horarios-livres", Handler: p(atendente, 60, m.horariosLivres)},
		{Metodo: http.MethodGet, Caminho: "/v1/conversas/{id}/reunioes", Handler: p(atendente, 240, m.listarReunioes)},
		{Metodo: http.MethodPost, Caminho: "/v1/conversas/{id}/reunioes", Handler: limitarCorpo(p(atendente, 30, m.marcarReuniao))},
		{Metodo: http.MethodDelete, Caminho: "/v1/reunioes/{id}", Handler: p(atendente, 30, m.desmarcarReuniao)},
	}, m.rotasAgendar(v)...)
}

func responder(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("agenda: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

// falhar traduz o erro do caso de uso no status do contrato; o que não é do domínio vira 500 sem detalhe.
func falhar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	switch {
	case errors.Is(err, ErrNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
	case errors.Is(err, ErrNaoConectada):
		sessao.Problema(w, http.StatusConflict, "agenda nao conectada")
	case errors.Is(err, ErrOcupado):
		sessao.Problema(w, http.StatusConflict, "horario ocupado")
	case errors.Is(err, ErrJaTemReuniao):
		sessao.Problema(w, http.StatusConflict, "a conversa ja tem reuniao futura")
	case errors.Is(err, ErrChaveEmUso):
		sessao.Problema(w, http.StatusConflict, "chave de idempotencia ja usada em outra conversa")
	case errors.Is(err, ErrForaDoHorario):
		sessao.Problema(w, http.StatusUnprocessableEntity, "horario fora do atendimento")
	case errors.Is(err, ErrSemPermissao):
		sessao.Problema(w, http.StatusForbidden, "sem permissao")
	case errors.Is(err, ErrConfigInvalida):
		sessao.Problema(w, http.StatusUnprocessableEntity, "disponibilidade invalida")
	case errors.Is(err, ErrIntervalo), errors.Is(err, ErrCalendario):
		sessao.Problema(w, http.StatusBadRequest, "pedido invalido")
	case errors.Is(err, ErrGoogleFora):
		sessao.Problema(w, http.StatusServiceUnavailable, "google agenda indisponivel")
	default:
		slog.ErrorContext(r.Context(), "agenda: "+onde, "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
	}
}

func idDaRota(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if err := id.Scan(r.PathValue("id")); err != nil {
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
		return id, false
	}
	return id, true
}

// lerCorpo decodifica o JSON do pedido; 413 para corpo grande, 400 para o resto.
func lerCorpo(w http.ResponseWriter, r *http.Request, destino any) bool {
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, corpoMaxJSON)).Decode(destino)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return false
	}
	if err != nil {
		sessao.Problema(w, http.StatusBadRequest, "corpo invalido")
		return false
	}
	return true
}

// limitarCorpo dá 413 antes da sessão, como no módulo conversa.
func limitarCorpo(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > corpoMaxJSON {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		h(w, r)
	}
}
