package main

import (
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// Visualizações salvas do ClickNM, Lista e Quadro (spec 055-D, decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return tarefa.RotasClickNMVisualizacoes(d.usuarios.Validador(), d.pool, tarefa.Donos{Nomes: d.usuarios.Nomes})
	})
}
