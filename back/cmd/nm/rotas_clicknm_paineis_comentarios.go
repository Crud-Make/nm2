package main

import (
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// Discussão do painel do ClickNM (spec 055-I2; registro pela decisão 020): o nome dos mencionados vem do usuario.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return tarefa.RotasClickNMPaineisComentarios(d.usuarios.Validador(), d.pool, tarefa.Donos{Nomes: d.usuarios.Nomes})
	})
}
