package main

import (
	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Ações e configuração da rodada do Caco (spec 078).
func init() {
	registrar(func(d dependencias) []rota.Rota { return agente.RotasCaco(d.usuarios.Validador(), d.pool) })
}
