package agente

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpoMaxLigado é o corpo-max do contrato no PUT .../ligado.
const corpoMaxLigado = 256

// Modulo é a porta das rotas de configuração dos agentes; o main o monta.
type Modulo struct {
	pool       *pgxpool.Pool
	nicho      Nicho
	temChaveIA bool
}

// New recebe o pool, as instruções do nicho e se há ANTHROPIC_API_KEY; o main é o dono de tudo isso.
func New(pool *pgxpool.Pool, n Nicho, temChaveIA bool) *Modulo {
	return &Modulo{pool: pool, nicho: n, temChaveIA: temChaveIA}
}

// Rotas devolve GET /v1/agentes (atendente vê) e PUT /v1/agentes/{papel}/ligado (só admin).
func (m *Modulo) Rotas(v sessao.Validador) []rota.Rota {
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/agentes",
			Handler: sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), m.listarHTTP)},
		{Metodo: http.MethodPut, Caminho: "/v1/agentes/{papel}/ligado",
			Handler: limitarCorpo(sessao.Proteger(v, sessao.Admin, limite.Novo(30, time.Minute), m.ligarHTTP))},
	}
}

type agenteJSON struct {
	Papel           string `json:"papel"`
	Ligado          bool   `json:"ligado"`
	VersaoPublicada int32  `json:"versaoPublicada"`
}

func paraJSON(a Agente) agenteJSON {
	return agenteJSON(a)
}

func (m *Modulo) listarHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	as, err := m.Listar(r.Context(), tenant)
	if err != nil {
		falhar(w, r, "listar", err)
		return
	}
	itens := make([]agenteJSON, 0, len(as))
	for _, a := range as {
		itens = append(itens, paraJSON(a))
	}
	responder(w, http.StatusOK, map[string]any{"itens": itens})
}

func (m *Modulo) ligarHTTP(w http.ResponseWriter, r *http.Request) {
	var corpo struct {
		Ligado *bool `json:"ligado"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, corpoMaxLigado))
	dec.DisallowUnknownFields()
	err := dec.Decode(&corpo)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return
	}
	if err != nil || corpo.Ligado == nil {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	a, err := m.Ligar(r.Context(), tenant, r.PathValue("papel"), *corpo.Ligado)
	if err != nil {
		falhar(w, r, "ligar", err)
		return
	}
	responder(w, http.StatusOK, paraJSON(a))
}

func responder(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("agente: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

func falhar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	switch {
	case errors.Is(err, ErrPapelInvalido):
		sessao.Problema(w, http.StatusBadRequest, "papel invalido")
		return
	case errors.Is(err, ErrSemChaveIA):
		sessao.Problema(w, http.StatusConflict, "O atendimento automático ainda não foi configurado no servidor")
		return
	}
	slog.ErrorContext(r.Context(), "agente: "+onde, "erro", err)
	sessao.Problema(w, http.StatusInternalServerError, "erro interno")
}

// limitarCorpo dá 413 antes da sessão, como nos outros módulos.
func limitarCorpo(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > corpoMaxLigado {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		h(w, r)
	}
}
