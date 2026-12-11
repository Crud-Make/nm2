package minutas

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpoMaxRelatorio cabe o relatório de 60 mil caracteres em UTF-8, como no x-limites.
const corpoMaxRelatorio = 256 << 10

// rotasPesquisaProfunda: pedir, listar, ver e revisar o relatório (spec 066-E).
func (m *Modulo) rotasPesquisaProfunda(proteger func(int, http.HandlerFunc) http.HandlerFunc) []rota.Rota {
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/pesquisas-profundas", Handler: proteger(120, m.listarPesquisasHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/pesquisas-profundas", Handler: limitarCorpo(corpoMaxPedir, proteger(5, m.pedirPesquisaHTTP))},
		{Metodo: http.MethodGet, Caminho: "/v1/pesquisas-profundas/{id}", Handler: proteger(120, m.verPesquisaHTTP)},
		{Metodo: http.MethodPut, Caminho: "/v1/pesquisas-profundas/{id}/relatorio", Handler: limitarCorpo(corpoMaxRelatorio, proteger(30, m.editarRelatorioHTTP))},
	}
}

func (m *Modulo) pedirPesquisaHTTP(w http.ResponseWriter, r *http.Request) {
	var c struct {
		Pergunta          string `json:"pergunta"`
		Sigilosa          bool   `json:"sigilosa"`
		ChaveIdempotencia string `json:"chaveIdempotencia"`
	}
	if !lerJSON(w, r, &c) {
		return
	}
	var chave pgtype.UUID
	if chave.Scan(c.ChaveIdempotencia) != nil {
		sessao.Problema(w, http.StatusBadRequest, "pedido invalido")
		return
	}
	p, err := m.PedirPesquisa(r.Context(), PedidoPesquisa{Quem: quemDe(r), Pergunta: c.Pergunta, Sigilosa: c.Sigilosa, Chave: chave})
	responderPesquisa(w, r, http.StatusAccepted, p, err)
}

func (m *Modulo) listarPesquisasHTTP(w http.ResponseWriter, r *http.Request) {
	ps, err := m.ListarPesquisas(r.Context(), quemDe(r))
	if err != nil {
		responderErro(w, r, "listar pesquisas profundas", err)
		return
	}
	responder(w, http.StatusOK, map[string]any{"itens": ps})
}

func (m *Modulo) verPesquisaHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	p, err := m.VerPesquisa(r.Context(), quemDe(r), id)
	responderPesquisa(w, r, http.StatusOK, p, err)
}

func (m *Modulo) editarRelatorioHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	var c struct {
		Relatorio string `json:"relatorio"`
	}
	if !lerJSON(w, r, &c) {
		return
	}
	p, err := m.EditarRelatorio(r.Context(), quemDe(r), id, c.Relatorio)
	responderPesquisa(w, r, http.StatusOK, p, err)
}

func responderPesquisa(w http.ResponseWriter, r *http.Request, status int, p PesquisaProfunda, err error) {
	switch {
	case errors.Is(err, ErrPedidoInvalido):
		sessao.Problema(w, http.StatusUnprocessableEntity, "pergunta ou relatorio fora do limite")
	case errors.Is(err, ErrNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "pesquisa profunda nao encontrada")
	case errors.Is(err, ErrEstado):
		sessao.Problema(w, http.StatusConflict, "a pesquisa profunda ainda nao terminou")
	case err != nil:
		responderErro(w, r, "pesquisa profunda", err)
	default:
		responder(w, status, p)
	}
}
