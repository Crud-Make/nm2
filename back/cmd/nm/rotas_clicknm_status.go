package main

import (
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// Status por nó, templates de status e o lugar da tarefa do ClickNM (spec 055-A1, decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return tarefa.RotasClickNMStatus(d.usuarios.Validador(), d.pool)
	})
}
