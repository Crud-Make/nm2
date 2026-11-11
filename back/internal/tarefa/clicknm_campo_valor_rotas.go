package tarefa

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

const (
	caminhoValorCampo = "/v1/tarefas/{id}/campos/{campoId}"
	caminhoVotoCampo  = caminhoValorCampo + "/voto"
)

// RotasClickNMCamposValores entrega o valor e o voto dos campos personalizados na tarefa (spec 055-C), do atendente.
func RotasClickNMCamposValores(v sessao.Validador, b Transacional, d Donos) []rota.Rota {
	p := func(h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(60, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodPut, Caminho: caminhoValorCampo, Handler: limitarCorpo(corpoMaxTarefa, p(preencherCampoHTTP(b, d)))},
		{Metodo: http.MethodDelete, Caminho: caminhoValorCampo, Handler: p(limparCampoHTTP(b, d))},
		{Metodo: http.MethodPost, Caminho: caminhoVotoCampo, Handler: p(votarCampoHTTP(b, true))},
		{Metodo: http.MethodDelete, Caminho: caminhoVotoCampo, Handler: p(votarCampoHTTP(b, false))},
	}
}

// campoDoCaminho lê {id} (a tarefa que a pessoa vê, antes do corpo) e {campoId}; inválido é 404.
func campoDoCaminho(w http.ResponseWriter, r *http.Request, b Banco) (tarefa, campo pgtype.UUID, ok bool) {
	if tarefa, ok = tarefaDoCaminho(w, r, b); !ok {
		return tarefa, campo, false
	}
	if campo.Scan(r.PathValue("campoId")) != nil {
		sessao.Problema(w, http.StatusNotFound, tituloCampoNaoEncontrado)
		return tarefa, campo, false
	}
	return tarefa, campo, true
}

type corpoValorCampo struct {
	Valor json.RawMessage `json:"valor"`
}

func preencherCampoHTTP(b Transacional, d Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tarefa, campo, ok := campoDoCaminho(w, r, b)
		if !ok {
			return
		}
		var c corpoValorCampo
		if err := lerCorpo(r, &c); err != nil || c.Valor == nil {
			recusarCorpo(w, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		v, err := PreencherCampo(r.Context(), b, d, quem, tarefa, campo, c.Valor)
		responderOuFalhar(w, r, "preencher campo", http.StatusOK, v, err)
	}
}

func limparCampoHTTP(b Transacional, d Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tarefa, campo, ok := campoDoCaminho(w, r, b)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		_, err := PreencherCampo(r.Context(), b, d, quem, tarefa, campo, nil)
		responderOuFalhar(w, r, "limpar campo", http.StatusNoContent, nil, err)
	}
}

// votarCampoHTTP: o voto é idempotente pela chave primária; a Idempotency-Key só é conferida no formato.
func votarCampoHTTP(b Transacional, votar bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := chaveValidaOuRecusa(w, r); !ok {
			return
		}
		tarefa, campo, ok := campoDoCaminho(w, r, b)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		v, err := VotarCampo(r.Context(), b, quem, tarefa, campo, votar)
		responderOuFalhar(w, r, "votar no campo", http.StatusOK, v, err)
	}
}
