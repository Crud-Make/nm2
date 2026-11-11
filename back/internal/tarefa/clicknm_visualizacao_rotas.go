package tarefa

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// corpo-max do contrato no POST e no PATCH das visualizações.
const corpoMaxVisualizacao = 32768

var donosDaConsulta = conjunto(donoEscritorio, noEspaco, noPasta, noLista)

// RotasClickNMVisualizacoes entrega as visualizações salvas do ClickNM (spec 055-D, itens 28 a 30).
func RotasClickNMVisualizacoes(v sessao.Validador, b Transacional, d Donos) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/clicknm/visualizacoes", Handler: proteger(120, listarVisualizacoesHTTP(b, d))},
		{Metodo: http.MethodPost, Caminho: "/v1/clicknm/visualizacoes", Handler: limitarCorpo(corpoMaxVisualizacao, proteger(30, criarVisualizacaoHTTP(b, d)))},
		{Metodo: http.MethodGet, Caminho: "/v1/clicknm/visualizacoes/{id}", Handler: proteger(120, verVisualizacaoHTTP(b, d))},
		{Metodo: http.MethodPatch, Caminho: "/v1/clicknm/visualizacoes/{id}", Handler: limitarCorpo(corpoMaxVisualizacao, proteger(60, editarVisualizacaoHTTP(b, d)))},
		{Metodo: http.MethodDelete, Caminho: "/v1/clicknm/visualizacoes/{id}", Handler: proteger(30, apagarVisualizacaoHTTP(b))},
	}
}

func listarVisualizacoesHTTP(b Transacional, dn Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		d := DonoVisualizacao{Tipo: r.URL.Query().Get("donoTipo")}
		var id pgtype.UUID
		if d.Tipo != donoEscritorio {
			if !donosDaConsulta[d.Tipo] || id.Scan(r.URL.Query().Get("donoId")) != nil {
				sessao.Problema(w, http.StatusBadRequest, "Dono da visualização inválido")
				return
			}
			d.ID = id.String()
		}
		quem, _ := sessao.Ler(r.Context())
		itens, err := ListarVisualizacoes(r.Context(), b, dn, quem, d)
		responderOuFalhar(w, r, "listar visualizações", http.StatusOK, map[string]any{"itens": itens}, err)
	}
}

func criarVisualizacaoHTTP(b Transacional, dn Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		chave, ok := chaveValidaOuRecusa(w, r)
		if !ok {
			return
		}
		var n NovaVisualizacao
		if err := lerCorpo(r, &n); err != nil {
			recusarCorpo(w, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		v, err := CriarVisualizacao(r.Context(), b, dn, quem, n, chave)
		responderOuFalhar(w, r, "criar visualização", http.StatusCreated, v, err)
	}
}

// visualizacaoDoCaminho acha a visualização do {id} antes do corpo: a de outro tenant, a privada de outra pessoa e a
// de espaço privado sem acesso são 404, nunca 400.
func visualizacaoDoCaminho(w http.ResponseWriter, r *http.Request, b Banco) (pgtype.UUID, bool) {
	id, ok := noDoCaminho(w, r)
	if !ok {
		return id, false
	}
	quem, _ := sessao.Ler(r.Context())
	if _, err := buscarVisualizacao(r.Context(), db.New(b), quem, id); err != nil {
		falharClickNM(w, r, "achar visualização", err)
		return id, false
	}
	return id, true
}

func verVisualizacaoHTTP(b Transacional, dn Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := noDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		v, err := VerVisualizacao(r.Context(), b, dn, quem, id)
		responderOuFalhar(w, r, "ver visualização", http.StatusOK, v, err)
	}
}

func editarVisualizacaoHTTP(b Transacional, dn Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := visualizacaoDoCaminho(w, r, b)
		if !ok {
			return
		}
		var e EdicaoVisualizacao
		if err := lerCorpo(r, &e); err != nil {
			recusarCorpo(w, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		v, err := EditarVisualizacao(r.Context(), b, dn, quem, id, e)
		responderOuFalhar(w, r, "editar visualização", http.StatusOK, v, err)
	}
}

func apagarVisualizacaoHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := noDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		err := ApagarVisualizacao(r.Context(), b, quem, id)
		responderOuFalhar(w, r, "apagar visualização", http.StatusNoContent, nil, err)
	}
}
