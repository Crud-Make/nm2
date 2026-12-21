package main

import (
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Ligar a tarefa importada à pasta do cliente (spec 096, item 15); a porta é a da fase vinculos.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return tarefa.RotasClickNMPasta(d.usuarios.Validador(), tarefa.PastaHTTP{
			Banco: d.pool, Pasta: pastaDoCliente{pool: d.pool, midias: d.e.midias, base: d.m.base},
		})
	})
}
