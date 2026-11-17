package orquestrador

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpoMax é o corpo-max do aprovar e do recusar no contrato.
const corpoMax = 1024

const tituloNaoEncontrada = "proposta não encontrada"

var statusValidos = map[string]bool{statusAberta: true, statusExecutando: true, statusAprovada: true, statusRecusada: true, statusNaoSeAplica: true}

// Rotas entrega as propostas do Orquestrador (spec 044), protegidas por sessão, papel atendente e limite por sessão.
func (m *Modulo) Rotas(v sessao.Validador) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/propostas", Handler: proteger(120, m.listarHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/propostas/{id}/aprovar", Handler: limitarCorpo(corpoMax, proteger(30, m.aprovarHTTP))},
		{Metodo: http.MethodPost, Caminho: "/v1/propostas/{id}/recusar", Handler: limitarCorpo(corpoMax, proteger(30, m.recusarHTTP))},
	}
}

func (m *Modulo) listarHTTP(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	if status == "" {
		status = statusAberta
	}
	var conversaID pgtype.UUID
	if c := r.URL.Query().Get("conversaId"); c != "" && conversaID.Scan(c) != nil {
		sessao.Problema(w, http.StatusBadRequest, "conversaId inválido")
		return
	}
	if !statusValidos[status] {
		sessao.Problema(w, http.StatusBadRequest, "status inválido")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	itens, err := m.Listar(r.Context(), quem.TenantID, status, conversaID)
	if err != nil {
		falhar(w, r, "listar", err)
		return
	}
	responder(w, map[string]any{"itens": itens})
}

func (m *Modulo) aprovarHTTP(w http.ResponseWriter, r *http.Request) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrada)
		return
	}
	quem, _ := sessao.Ler(r.Context())
	p, err := m.Aprovar(r.Context(), quem.TenantID, quem.UsuarioID, id)
	responderDecisao(w, r, p, err)
}

func (m *Modulo) recusarHTTP(w http.ResponseWriter, r *http.Request) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrada)
		return
	}
	var corpo struct {
		Motivo string `json:"motivo"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&corpo); err != nil && !errors.Is(err, io.EOF) {
		recusarCorpo(w, err)
		return
	}
	quem, _ := sessao.Ler(r.Context())
	p, err := m.Recusar(r.Context(), quem.TenantID, quem.UsuarioID, id, corpo.Motivo)
	responderDecisao(w, r, p, err)
}

func responderDecisao(w http.ResponseWriter, r *http.Request, p Proposta, err error) {
	switch {
	case errors.Is(err, ErrNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrada)
	case errors.Is(err, ErrJaDecidida):
		sessao.Problema(w, http.StatusConflict, "proposta já decidida por outra pessoa")
	case errors.Is(err, ErrMotivoLongo):
		sessao.Problema(w, http.StatusBadRequest, "motivo acima de 300 caracteres")
	case err != nil:
		falhar(w, r, "decidir", err)
	default:
		responder(w, p)
	}
}

// limitarCorpo recusa com 413 o corpo grande antes da sessão; o sem Content-Length para na leitura.
func limitarCorpo(maximo int64, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > maximo {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maximo)
		h(w, r)
	}
}

func recusarCorpo(w http.ResponseWriter, err error) {
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return
	}
	sessao.Problema(w, http.StatusBadRequest, "corpo inválido")
}

func responder(w http.ResponseWriter, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("orquestrador: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

// falhar loga o erro interno e responde 500 sem detalhe.
func falhar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	slog.ErrorContext(r.Context(), "orquestrador: "+onde, "erro", err)
	sessao.Problema(w, http.StatusInternalServerError, "erro interno")
}
