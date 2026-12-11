package main

import "github.com/Crud-Make/nm2/api/internal/plataforma/rota"

// Senha do segundo cérebro (spec 065, decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return d.usuarios.RotasCerebro()
	})
}

// travarCerebro põe a senha do segundo cérebro na frente das rotas do manual e da base de conhecimento (spec 065).
func travarCerebro(d dependencias, rotas []rota.Rota) []rota.Rota {
	for i := range rotas {
		rotas[i].Handler = d.usuarios.TravarCerebro(rotas[i].Handler)
	}
	return rotas
}
