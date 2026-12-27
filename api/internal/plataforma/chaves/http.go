package chaves

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Os números batem com x-limites do contrato.
const (
	corpoMaxTrocar = 4096
	chaveMin       = 20
	chaveMax       = 512
)

// Modulo é a Central de chaves: as rotas do dono da plataforma e a Fonte que a IA e o embedding consultam.
type Modulo struct {
	fonte    *Fonte
	testador testador
}

// New monta a Central; env são as chaves do .env, a reserva quando a tela não tem a do provedor (decisão 013).
func New(pool *pgxpool.Pool, c *cifra.Cifra, env map[Provedor]string, cliente *http.Client) *Modulo {
	return &Modulo{fonte: novaFonte(db.New(pool), c, env), testador: novoProvedorHTTP(cliente)}
}

// Fonte é a chave em uso por provedor, a mesma que as rotas trocam.
func (m *Modulo) Fonte() *Fonte { return m.fonte }

// Rotas só respondem ao dono da plataforma; a qualquer outro, inclusive admin, 404 (cenário 9).
func (m *Modulo) Rotas(v sessao.Validador) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), soDono(h))
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/plataforma/chaves", Handler: proteger(60, m.listarHTTP)},
		{Metodo: http.MethodPut, Caminho: "/v1/plataforma/chaves/{provedor}", Handler: recusarGrande(proteger(10, m.trocarHTTP))},
		{Metodo: http.MethodDelete, Caminho: "/v1/plataforma/chaves/{provedor}", Handler: proteger(10, m.removerHTTP)},
	}
}

func soDono(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if quem, _ := sessao.Ler(r.Context()); !quem.DonoPlataforma {
			sessao.Problema(w, http.StatusNotFound, "nao encontrado")
			return
		}
		h(w, r)
	}
}

// recusarGrande devolve 413 antes da sessão: ninguém gasta consulta de sessão com corpo que não serve.
func recusarGrande(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > corpoMaxTrocar {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, corpoMaxTrocar)
		h(w, r)
	}
}

func (m *Modulo) listarHTTP(w http.ResponseWriter, r *http.Request) {
	itens, err := m.Listar(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "chaves: listar", "erro", err)
		sessao.Problema(w, http.StatusServiceUnavailable, "nao deu para ler as chaves agora")
		return
	}
	responder(w, map[string]any{"itens": itens})
}

func (m *Modulo) trocarHTTP(w http.ResponseWriter, r *http.Request) {
	p, ok := provedor(r)
	if !ok {
		sessao.Problema(w, http.StatusNotFound, "provedor nao encontrado")
		return
	}
	var corpo struct {
		Chave string `json:"chave"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var grande *http.MaxBytesError
	if err := dec.Decode(&corpo); errors.As(err, &grande) {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return
	} else if err != nil {
		sessao.Problema(w, http.StatusBadRequest, "corpo invalido")
		return
	}
	chave := strings.TrimSpace(corpo.Chave)
	if n := len([]rune(chave)); n < chaveMin || n > chaveMax {
		sessao.Problema(w, http.StatusBadRequest, "chave de 20 a 512 caracteres")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	e, err := m.Trocar(r.Context(), quem, p, chave)
	switch {
	case errors.Is(err, ErrRecusada):
		sessao.Problema(w, http.StatusUnprocessableEntity, "o provedor recusou a chave")
	case errors.Is(err, ErrSemCredito):
		sessao.Problema(w, http.StatusUnprocessableEntity, "a conta do provedor está sem crédito")
	case errors.Is(err, ErrIndisponivel):
		slog.WarnContext(r.Context(), "chaves: teste no provedor falhou", "provedor", p, "erro", err)
		sessao.Problema(w, http.StatusServiceUnavailable, "nao deu para testar agora")
	case err != nil:
		slog.ErrorContext(r.Context(), "chaves: trocar", "provedor", p, "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
	default:
		responder(w, e)
	}
}

func (m *Modulo) removerHTTP(w http.ResponseWriter, r *http.Request) {
	p, ok := provedor(r)
	if !ok {
		sessao.Problema(w, http.StatusNotFound, "provedor nao encontrado")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	e, err := m.Remover(r.Context(), quem, p)
	if err != nil {
		slog.ErrorContext(r.Context(), "chaves: remover", "provedor", p, "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
		return
	}
	responder(w, e)
}

func provedor(r *http.Request) (Provedor, bool) {
	p := Provedor(r.PathValue("provedor"))
	return p, slices.Contains(provedores, p)
}

func responder(w http.ResponseWriter, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(corpo) // cliente que já foi embora não é erro
}
