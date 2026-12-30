package main

import (
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Acervo na pasta do cliente: buscar fontes importadas e vincular ou soltar sem novo upload.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return controladoria.RotasAcervo(d.usuarios.Validador(), d.pool, tarefasTravadas(d.pool))
	})
}
