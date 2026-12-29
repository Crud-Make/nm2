// Package campo é o cadastro dos campos personalizados do ClickNM (spec 055-C): criar, editar, lixeira e campos da lista.
package campo

import (
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// corpoMaxCampo é o corpo-max do POST e do PATCH do campo no contrato.
const corpoMaxCampo = 32768

// RotasClickNMCampos entrega a configuração dos campos (spec 055-C): o gestor configura, o atendente lê os em vigor.
func RotasClickNMCampos(v sessao.Validador, b tarefa.Transacional) []rota.Rota {
	proteger := func(minimo sessao.Papel, porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, minimo, limite.Novo(porMinuto, time.Minute), h)
	}
	gerir := func(h http.HandlerFunc) http.HandlerFunc { return proteger(sessao.Gestor, 30, h) }
	const campo, daLista = "/v1/clicknm/campos/{id}", "/v1/clicknm/listas/{id}/campos/{campoId}"
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/clicknm/campos", Handler: proteger(sessao.Gestor, 60, listarCamposHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/clicknm/campos", Handler: tarefa.LimitarCorpo(corpoMaxCampo, gerir(criarCampoHTTP(b)))},
		{Metodo: http.MethodPatch, Caminho: campo, Handler: tarefa.LimitarCorpo(corpoMaxCampo, gerir(editarCampoHTTP(b)))},
		{Metodo: http.MethodDelete, Caminho: campo, Handler: gerir(apagarCampoHTTP(b))},
		{Metodo: http.MethodPost, Caminho: campo + "/restaurar", Handler: gerir(restaurarCampoHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/clicknm/listas/{id}/campos", Handler: proteger(sessao.Atendente, 120, tarefa.ListarCamposDaListaHTTP(b))},
		{Metodo: http.MethodPut, Caminho: daLista, Handler: gerir(acrescentarCampoHTTP(b))},
		{Metodo: http.MethodDelete, Caminho: daLista, Handler: gerir(tirarCampoHTTP(b))},
	}
}
