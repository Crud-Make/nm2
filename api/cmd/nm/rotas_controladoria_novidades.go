package main

import (
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Novidades da Controladoria: o que o Caco fez nas pastas.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return controladoria.RotasNovidades(d.usuarios.Validador(), d.pool)
	})
}
