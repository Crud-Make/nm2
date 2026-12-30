package main

import (
	"github.com/Crud-Make/nm2/api/internal/orquestrador/pesquisas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// O que o Caco pesquisou na internet, ou recusou, para a direção (spec 115, decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return pesquisas.Rotas(d.usuarios.Validador(), d.pool, pessoasDoCaco(d.pool).Donos.Nomes)
	})
}
