package main

import "github.com/Crud-Make/nm2/back/internal/plataforma/rota"

// Agenda, conexões, captação e automações (decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		v := d.usuarios.Validador()
		rotas := d.m.agenda.Rotas(v)
		rotas = append(rotas, d.m.conexoes.Rotas(v)...)
		rotas = append(rotas, d.m.captacao.Rotas(v)...)
		return append(rotas, d.m.automacao.Rotas(v)...)
	})
}
