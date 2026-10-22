// Package rota define a entrada do router que cada módulo entrega à plataforma.
package rota

import "net/http"

// Rota é uma entrada do router. A lista completa de rotas é o que o teste do inventário compara com o
// contrato (contrato/openapi.yaml): rota registrada e ausente lá, ou o contrário, reprova o build.
type Rota struct {
	Metodo  string
	Caminho string
	Handler http.HandlerFunc
}
