package main

import (
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// Consulta dos cards dos painéis do ClickNM (spec 055-I, decisão 025; registro pela decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return tarefa.RotasClickNMCards(d.usuarios.Validador(), d.pool)
	})
}
