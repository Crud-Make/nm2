package main

import "github.com/Crud-Make/nm2/api/internal/plataforma/rota"

// Cartão do agente da equipe: ver, aceitar e recusar a proposta (spec 057, decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return montarInterno(d.cfg, d.pool, d.m).Rotas(d.usuarios.Validador())
	})
}
