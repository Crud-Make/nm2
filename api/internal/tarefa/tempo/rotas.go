package tempo

import (
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

const tituloTempoNaoEncontrado = "Lançamento não encontrado"

// RotasClickNMTempo entrega o controle de tempo (spec 055-G): cronômetro, lançamentos, estimativas e folha de horas;
// todas respeitam o espaço privado da A1 (404).
func RotasClickNMTempo(v sessao.Validador, b tarefa.Transacional, d tarefa.Donos) []rota.Rota {
	p := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/clicknm/cronometro", Handler: p(120, verCronometroHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/clicknm/cronometro/parar", Handler: p(30, pararCronometroHTTP(b, d))},
		{Metodo: http.MethodPost, Caminho: "/v1/tarefas/{id}/cronometro", Handler: p(30, iniciarCronometroHTTP(b, d))},
		{Metodo: http.MethodGet, Caminho: "/v1/tarefas/{id}/tempo", Handler: p(120, listarTempoHTTP(b, d))},
		{Metodo: http.MethodPost, Caminho: "/v1/tarefas/{id}/tempo", Handler: tarefa.LimitarCorpo(corpoMaxTempo, p(30, lancarTempoHTTP(b, d)))},
		{Metodo: http.MethodPatch, Caminho: "/v1/clicknm/tempo/{id}", Handler: tarefa.LimitarCorpo(corpoMaxTempo, p(30, editarTempoHTTP(b, d)))},
		{Metodo: http.MethodDelete, Caminho: "/v1/clicknm/tempo/{id}", Handler: p(30, apagarTempoHTTP(b))},
		{Metodo: http.MethodPut, Caminho: "/v1/tarefas/{id}/estimativas", Handler: tarefa.LimitarCorpo(corpoMaxTempo, p(30, gravarEstimativasHTTP(b)))},
		{Metodo: http.MethodGet, Caminho: "/v1/clicknm/folha", Handler: p(60, verFolhaHTTP(b, d))},
		{Metodo: http.MethodGet, Caminho: "/v1/clicknm/folha.csv", Handler: p(20, exportarFolhaHTTP(b, d))},
	}
}

// tempoDoCaminho lê o {id} do lançamento; inválido é 404, como o inexistente.
func tempoDoCaminho(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, tituloTempoNaoEncontrado)
		return id, false
	}
	return id, true
}

// falharTempo responde aos erros do controle de tempo e cai no tarefa.FalharClickNM (e no falhar do módulo) no resto.
func falharTempo(w http.ResponseWriter, r *http.Request, onde string, err error) {
	switch {
	case errors.Is(err, ErrTempoNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, tituloTempoNaoEncontrado)
	case errors.Is(err, ErrSemCronometro):
		sessao.Problema(w, http.StatusNotFound, "Nenhum cronômetro ativo")
	case errors.Is(err, ErrPessoaDaFolha):
		sessao.Problema(w, http.StatusNotFound, "Pessoa não encontrada")
	case errors.Is(err, tarefa.ErrNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, tarefa.TituloNaoEncontrada)
	case errors.Is(err, ErrCronometroAtivo):
		sessao.Problema(w, http.StatusConflict, "O cronômetro está correndo: pare antes")
	case errors.Is(err, ErrSoDonoDoTempo):
		sessao.Problema(w, http.StatusForbidden, "Só quem lançou, o gestor ou o admin mexe no lançamento")
	case errors.Is(err, ErrSoGestorTempo):
		sessao.Problema(w, http.StatusForbidden, "Só o gestor ou o admin mexe no tempo de outra pessoa")
	default:
		tarefa.FalharClickNM(w, r, onde, err)
	}
}
