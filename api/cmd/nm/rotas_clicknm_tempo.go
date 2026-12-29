package main

import (
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/tempo"
)

// Controle de tempo do ClickNM: cronômetro, lançamentos, estimativas e folha de horas (spec 055-G, decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return tempo.RotasClickNMTempo(d.usuarios.Validador(), d.pool, tarefa.Donos{Nomes: d.usuarios.Nomes})
	})
}
