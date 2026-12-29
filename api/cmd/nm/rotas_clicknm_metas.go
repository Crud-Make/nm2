package main

import (
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/meta"
)

// Metas do ClickNM: pastas, metas, alvos e a atualização manual do alvo (spec 055-H, decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return meta.RotasClickNMMetas(d.usuarios.Validador(), d.pool, tarefa.Donos{Nomes: d.usuarios.Nomes})
	})
}
