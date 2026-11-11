package main

import (
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// Consulta das tarefas das visualizações do ClickNM (spec 055-D, decisão 025; registro pela decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return tarefa.RotasClickNMConsulta(d.usuarios.Validador(), d.pool)
	})
}
