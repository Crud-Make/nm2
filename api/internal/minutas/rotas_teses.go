package minutas

import (
	"net/http"

	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// rotasTeses são o banco de teses do escritório (spec 066-B).
func (m *Modulo) rotasTeses(proteger func(int, http.HandlerFunc) http.HandlerFunc) []rota.Rota {
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/teses-minuta", Handler: proteger(120, m.listarTesesHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/teses-minuta", Handler: limitarCorpo(corpoMaxTese, proteger(30, m.criarTeseHTTP))},
		{Metodo: http.MethodPut, Caminho: "/v1/teses-minuta/{id}", Handler: limitarCorpo(corpoMaxTese, proteger(30, m.editarTeseHTTP))},
		{Metodo: http.MethodDelete, Caminho: "/v1/teses-minuta/{id}", Handler: proteger(30, m.apagarTeseHTTP)},
	}
}
