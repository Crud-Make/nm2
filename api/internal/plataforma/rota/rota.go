// Package rota define a rota que cada módulo entrega à plataforma.
package rota

import "net/http"

// Rota é conferida contra o contrato pelo teste do inventário.
type Rota struct {
	Metodo  string
	Caminho string
	Handler http.HandlerFunc
}
