package main

import (
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// Valor e voto dos campos personalizados na tarefa do ClickNM (spec 055-C, decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return tarefa.RotasClickNMCamposValores(d.usuarios.Validador(), d.pool, tarefa.Donos{Nomes: d.usuarios.Nomes})
	})
}
