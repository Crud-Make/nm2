package busca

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

// corpoMax é o corpo-max do contrato: pergunta e 3 anteriores.
const corpoMax = 16384

// Rotas entrega a busca por texto e a pesquisa com IA, protegidas por sessão, papel e limite por sessão.
func Rotas(v sessao.Validador, b *Busca, inv *Investigador) []rota.Rota {
	texto := sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), b.textoHTTP)
	comIA := sessao.Proteger(v, sessao.Atendente, limite.Novo(10, time.Minute), inv.investigarHTTP)
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/busca", Handler: texto},
		{Metodo: http.MethodPost, Caminho: "/v1/busca/ia", Handler: limitarCorpo(comIA)},
	}
}

func (b *Busca) textoHTTP(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if n := len([]rune(q)); n < minQuery || n > maxQuery {
		sessao.Problema(w, http.StatusBadRequest, "Dados inválidos")
		return
	}
	id, _ := sessao.Ler(r.Context())
	rs, err := b.Texto(r.Context(), id.TenantID, q)
	if err != nil {
		falhar(w, r, err)
		return
	}
	responder(w, map[string]any{"resultados": rs})
}

type problemaIA struct {
	Status int    `json:"status"`
	Title  string `json:"title"`
	Motivo string `json:"motivo"`
}

type pedidoIA struct {
	Pergunta  string     `json:"pergunta"`
	Historico []Anterior `json:"historico"`
}

func (s *Investigador) investigarHTTP(w http.ResponseWriter, r *http.Request) {
	var p pedidoIA
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		sessao.Problema(w, http.StatusBadRequest, "Dados inválidos")
		return
	}
	if len([]rune(p.Pergunta)) > maxQuery || len(p.Historico) > maxHistorico {
		sessao.Problema(w, http.StatusBadRequest, "Dados inválidos")
		return
	}
	id, _ := sessao.Ler(r.Context())
	inv, err := s.Investigar(r.Context(), id.TenantID, p.Pergunta, p.Historico)
	var eia *ErroIA
	switch {
	case errors.Is(err, ErrPerguntaCurta):
		sessao.Problema(w, http.StatusUnprocessableEntity, "Escreva o que você quer investigar.")
	case errors.As(err, &eia):
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(problemaIA{Status: http.StatusServiceUnavailable, Title: "A IA não respondeu", Motivo: eia.Motivo}) // cliente que foi embora não é erro
	case err != nil:
		falhar(w, r, err)
	default:
		responder(w, inv)
	}
}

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

// falhar loga o erro interno e responde 500 sem detalhe (Security Gate).
func falhar(w http.ResponseWriter, r *http.Request, err error) {
	slog.ErrorContext(r.Context(), "busca", "erro", err)
	sessao.Problema(w, http.StatusInternalServerError, "erro interno")
}

func responder(w http.ResponseWriter, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("busca: responder", "erro", err)
	}
}
