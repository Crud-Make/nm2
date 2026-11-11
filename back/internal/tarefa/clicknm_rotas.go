package tarefa

import (
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpo-max da hierarquia no contrato.
const (
	corpoMaxEspaco = 4096
	corpoMaxNo     = 1024
)

// RotasClickNM entrega a árvore do ClickNM (spec 055-A1): o atendente lê, o gestor configura.
func RotasClickNM(v sessao.Validador, b Transacional) []rota.Rota {
	ler := func(h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), h)
	}
	gerir := func(maximo int64, h http.HandlerFunc) http.HandlerFunc {
		return limitarCorpo(maximo, sessao.Proteger(v, sessao.Gestor, limite.Novo(30, time.Minute), h))
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/clicknm/arvore", Handler: ler(arvoreHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/clicknm/espacos", Handler: gerir(corpoMaxEspaco, criarEspacoHTTP(b))},
		{Metodo: http.MethodPatch, Caminho: "/v1/clicknm/espacos/{id}", Handler: gerir(corpoMaxEspaco, editarEspacoHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/clicknm/espacos/{id}/pastas", Handler: gerir(corpoMaxNo, criarPastaHTTP(b))},
		{Metodo: http.MethodPatch, Caminho: "/v1/clicknm/pastas/{id}", Handler: gerir(corpoMaxNo, editarPastaHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/clicknm/listas", Handler: gerir(corpoMaxNo, criarListaHTTP(b))},
		{Metodo: http.MethodPatch, Caminho: "/v1/clicknm/listas/{id}", Handler: gerir(corpoMaxNo, editarListaHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/clicknm/listas/{id}/tarefas", Handler: ler(tarefasDaListaHTTP(b))},
	}
}
