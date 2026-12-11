package minutas

import (
	"errors"
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpoMaxJuris é o x-limites do POST /v1/minutas/jurisprudencia.
const corpoMaxJuris = 4 << 10

// RotasJurisprudencia entrega a busca de jurisprudência (spec 066-A), com o gasto de IA ligado pelo cmd/nm.
func (m *Modulo) RotasJurisprudencia(v sessao.Validador, g Gasto) []rota.Rota {
	h := sessao.Proteger(v, sessao.Atendente, limite.Novo(10, time.Minute), func(w http.ResponseWriter, r *http.Request) {
		m.buscarJurisHTTP(w, r, g)
	})
	return []rota.Rota{{Metodo: http.MethodPost, Caminho: "/v1/minutas/jurisprudencia", Handler: limitarCorpo(corpoMaxJuris, h)}}
}

func (m *Modulo) buscarJurisHTTP(w http.ResponseWriter, r *http.Request, g Gasto) {
	var c struct {
		Tema         string   `json:"tema"`
		DocumentoIDs []string `json:"documentoIds"`
		Sigilosa     bool     `json:"sigilosa"`
	}
	if !lerJSON(w, r, &c) {
		return
	}
	ids, ok := lerIDs(c.DocumentoIDs)
	if !ok {
		sessao.Problema(w, http.StatusBadRequest, "documentoIds invalido")
		return
	}
	js, err := m.BuscarJurisprudencia(r.Context(), quemDe(r), BuscaJuris{Tema: c.Tema, DocumentoIDs: ids, Sigilosa: c.Sigilosa}, g)
	var fora ErrIAFora
	sobrou, temDado := errors.AsType[ErrDadoPessoalSobrou](err)
	switch {
	case temDado:
		problemaComDetalhe(w, http.StatusUnprocessableEntity, "dado pessoal no tema", sobrou.Error())
	case errors.Is(err, ErrJurisSigilosa):
		sessao.Problema(w, http.StatusUnprocessableEntity, "processo em segredo de justiça não vai para pesquisa externa")
	case errors.Is(err, ErrPedidoInvalido):
		sessao.Problema(w, http.StatusUnprocessableEntity, "tema ou documentos fora do limite")
	case errors.Is(err, ErrTetoIA):
		sessao.Problema(w, http.StatusTooManyRequests, "gasto de ia do mes no teto")
	case errors.As(err, &fora):
		problemaComDetalhe(w, http.StatusServiceUnavailable, "provedor de ia indisponivel", fora.Motivo)
	case err != nil:
		responderErro(w, r, "buscar jurisprudencia", err)
	default:
		responder(w, http.StatusOK, map[string]any{"julgados": js})
	}
}
