package tarefa

import (
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpoMaxCampo é o corpo-max do POST e do PATCH do campo no contrato.
const corpoMaxCampo = 32768

// RotasClickNMCampos entrega a configuração dos campos personalizados (spec 055-C, parte C1): o gestor configura, o
// atendente lê os campos em vigor na lista.
func RotasClickNMCampos(v sessao.Validador, b Transacional) []rota.Rota {
	proteger := func(minimo sessao.Papel, porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, minimo, limite.Novo(porMinuto, time.Minute), h)
	}
	gerir := func(h http.HandlerFunc) http.HandlerFunc { return proteger(sessao.Gestor, 30, h) }
	const campo, daLista = "/v1/clicknm/campos/{id}", "/v1/clicknm/listas/{id}/campos/{campoId}"
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/clicknm/campos", Handler: proteger(sessao.Gestor, 60, listarCamposHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/clicknm/campos", Handler: limitarCorpo(corpoMaxCampo, gerir(criarCampoHTTP(b)))},
		{Metodo: http.MethodPatch, Caminho: campo, Handler: limitarCorpo(corpoMaxCampo, gerir(editarCampoHTTP(b)))},
		{Metodo: http.MethodDelete, Caminho: campo, Handler: gerir(apagarCampoHTTP(b))},
		{Metodo: http.MethodPost, Caminho: campo + "/restaurar", Handler: gerir(restaurarCampoHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/clicknm/listas/{id}/campos", Handler: proteger(sessao.Atendente, 120, listarCamposDaListaHTTP(b))},
		{Metodo: http.MethodPut, Caminho: daLista, Handler: gerir(acrescentarCampoHTTP(b))},
		{Metodo: http.MethodDelete, Caminho: daLista, Handler: gerir(tirarCampoHTTP(b))},
	}
}
