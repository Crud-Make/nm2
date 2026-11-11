package tarefa

import (
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// RotasClickNMPaineisComentarios entrega a discussão do painel (spec 055-I2): ler e comentar no painel visível,
// editar e apagar só o autor.
func RotasClickNMPaineisComentarios(v sessao.Validador, b Transacional, d Donos) []rota.Rota {
	p := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	painel, comentario := "/v1/clicknm/visualizacoes/{id}/comentarios", "/v1/clicknm/comentarios-painel/{id}"
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: painel, Handler: p(120, listarComentariosPainelHTTP(b))},
		{Metodo: http.MethodPost, Caminho: painel, Handler: limitarCorpo(corpoMaxComentario, p(30, criarComentarioPainelHTTP(b, d)))},
		{Metodo: http.MethodPatch, Caminho: comentario, Handler: limitarCorpo(corpoMaxComentario, p(30, editarComentarioPainelHTTP(b)))},
		{Metodo: http.MethodDelete, Caminho: comentario, Handler: p(30, apagarComentarioPainelHTTP(b, d))},
	}
}
