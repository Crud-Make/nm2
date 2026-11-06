package main

import (
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Configuração dos campos personalizados do ClickNM: gerenciador, lixeira e campos da lista (spec 055-C, parte C1,
// decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return tarefa.RotasClickNMCampos(d.usuarios.Validador(), d.pool)
	})
}
