package main

import "github.com/Crud-Make/nm2/api/internal/plataforma/rota"

// Identidade do escritório: a base de todo agente (spec 062, decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return travarCerebro(d, d.m.agentes.RotasIdentidade(d.usuarios.Validador()))
	})
}
