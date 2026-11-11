package tarefa

import (
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpo-max das ligações e do lote no contrato.
const (
	corpoMaxLigacao = 512
	corpoMaxLote    = 16384
)

// RotasClickNMConversa entrega o que se conversa e se liga na tarefa (spec 055-B): comentários, reações, anexos,
// atividade, dependências, relações e o lote; todas respeitam o espaço privado da A1 (404).
func RotasClickNMConversa(v sessao.Validador, b Transacional, d Donos, arq Arquivos) []rota.Rota {
	p := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/tarefas/{id}/comentarios", Handler: p(120, listarComentariosHTTP(b, d))},
		{Metodo: http.MethodPost, Caminho: "/v1/tarefas/{id}/comentarios", Handler: limitarCorpo(corpoMaxComentario, p(30, criarComentarioHTTP(b, d)))},
		{Metodo: http.MethodPatch, Caminho: "/v1/clicknm/comentarios/{id}", Handler: limitarCorpo(corpoMaxComentario, p(30, editarComentarioHTTP(b, d)))},
		{Metodo: http.MethodDelete, Caminho: "/v1/clicknm/comentarios/{id}", Handler: p(30, apagarComentarioHTTP(b, arq))},
		{Metodo: http.MethodPut, Caminho: "/v1/clicknm/comentarios/{id}/reacoes/{emoji}", Handler: p(60, reagirComentarioHTTP(b, d, false))},
		{Metodo: http.MethodDelete, Caminho: "/v1/clicknm/comentarios/{id}/reacoes/{emoji}", Handler: p(60, reagirComentarioHTTP(b, d, true))},
		{Metodo: http.MethodPost, Caminho: "/v1/tarefas/{id}/anexos", Handler: limitarCorpo(corpoMaxAnexo, p(10, enviarAnexoHTTP(b, arq)))},
		{Metodo: http.MethodGet, Caminho: "/v1/clicknm/anexos/{id}", Handler: p(120, baixarAnexoHTTP(b, arq))},
		{Metodo: http.MethodDelete, Caminho: "/v1/clicknm/anexos/{id}", Handler: p(30, apagarAnexoHTTP(b, arq))},
		{Metodo: http.MethodGet, Caminho: "/v1/tarefas/{id}/atividade", Handler: p(120, atividadeHTTP(b, d))},
		{Metodo: http.MethodPost, Caminho: "/v1/tarefas/{id}/dependencias", Handler: limitarCorpo(corpoMaxLigacao, p(30, criarDependenciaHTTP(b)))},
		{Metodo: http.MethodDelete, Caminho: "/v1/tarefas/{id}/dependencias/{outraId}", Handler: p(30, apagarDependenciaHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/tarefas/{id}/relacoes", Handler: limitarCorpo(corpoMaxLigacao, p(30, criarRelacaoHTTP(b)))},
		{Metodo: http.MethodDelete, Caminho: "/v1/tarefas/{id}/relacoes/{outraId}", Handler: p(30, apagarRelacaoHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/tarefas/lote", Handler: limitarCorpo(corpoMaxLote, p(10, loteHTTP(b, d)))},
	}
}

// tarefaVisivelDoCaminho lê o {id} e aplica o espaço privado antes do corpo: a tarefa que a pessoa não vê é 404.
func tarefaVisivelDoCaminho(w http.ResponseWriter, r *http.Request, b Banco) (pgtype.UUID, bool) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return id, false
	}
	quem, _ := sessao.Ler(r.Context())
	if _, err := tarefaVisivel(r.Context(), b, quem, id); err != nil {
		falharConversa(w, r, "ver tarefa", err)
		return id, false
	}
	return id, true
}

// comentarioDoCaminho lê o {id} do comentário; inválido é 404, como o inexistente.
func comentarioDoCaminho(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, tituloComentarioNaoEncontrado)
		return id, false
	}
	return id, true
}

// falharConversa responde 404 do comentário e do anexo, 403 de quem não é o autor e cai no falharClickNM no resto.
func falharConversa(w http.ResponseWriter, r *http.Request, onde string, err error) {
	switch {
	case errors.Is(err, ErrComentarioNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, tituloComentarioNaoEncontrado)
	case errors.Is(err, ErrAnexoNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, tituloAnexoNaoEncontrado)
	case errors.Is(err, ErrSoAutor):
		sessao.Problema(w, http.StatusForbidden, "Só quem escreveu pode mudar isso")
	case errors.Is(err, ErrSemPermissaoAnexo):
		sessao.Problema(w, http.StatusForbidden, "Só quem enviou, o gestor ou o admin apaga o anexo")
	default:
		falharClickNM(w, r, onde, err)
	}
}
