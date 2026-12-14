package main

import (
	"github.com/Crud-Make/nm2/api/internal/listas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Listas da plataforma: as opções que o admin ajusta em Configurações (decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return listas.Rotas(d.usuarios.Validador(), d.pool)
	})
}
