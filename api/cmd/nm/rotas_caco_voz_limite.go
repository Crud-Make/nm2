package main

import (
	cacoproativo "github.com/Crud-Make/nm2/api/internal/caco"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Limite diário de gasto com voz ao vivo por escritório (decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return cacoproativo.RotasLimiteVoz(d.usuarios.Validador(), d.pool)
	})
}
