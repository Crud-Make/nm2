package main

import (
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

// Caixas de e-mail de movimentação (um e-mail por advogado), do admin (decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return processo.RotasCaixas(d.usuarios.Validador(), d.pool)
	})
}
