package main

import "github.com/Crud-Make/nm2/api/internal/plataforma/rota"

// Spec 112: a fila do que ensinaram ao Caco, decidida pela direção; handlers em internal/conhecimento.
func init() {
	registrar(func(d dependencias) []rota.Rota { return d.m.base.RotasPropostas(d.usuarios.Validador()) })
}
