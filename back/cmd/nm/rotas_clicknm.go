package main

import (
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// Hierarquia do ClickNM: árvore, espaços, pastas, listas e as tarefas da lista (spec 055-A1, decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return tarefa.RotasClickNM(d.usuarios.Validador(), d.pool)
	})
}
