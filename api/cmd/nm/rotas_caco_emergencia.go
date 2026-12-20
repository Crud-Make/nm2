package main

import (
	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Interrupção de emergência do Caco: suspender e retomar com motivo (spec 092).
func init() {
	registrar(func(d dependencias) []rota.Rota { return agente.RotasCacoEmergencia(d.usuarios.Validador(), d.pool) })
}
