package main

import "github.com/Crud-Make/nm2/api/internal/plataforma/rota"

// Configurações gerais (nome, foto, senha, escritório e logo), registradas à parte (decisão 020); a imagem fica no midia.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return d.usuarios.RotasConfiguracoes(d.e.midias)
	})
}
