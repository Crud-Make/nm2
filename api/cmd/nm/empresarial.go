package main

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/financeiro"
	"github.com/Crud-Make/nm2/api/internal/funil"
	"github.com/Crud-Make/nm2/api/internal/marketing"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/temporeal"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// rotasDoEmpresarial são as rotas dos módulos do Empresarial (specs 036 a 041), à parte para montarServidor
// caber no limite de tamanho de função conforme os módulos chegam.
func rotasDoEmpresarial(usuarios *usuario.Modulo, pool *pgxpool.Pool, hub *temporeal.Hub) []rota.Rota {
	rotas := financeiro.Rotas(usuarios.Validador(), pool)
	rotas = append(rotas, funil.Rotas(usuarios.Validador(), pool)...)
	rotas = append(rotas, marketing.Rotas(usuarios.Validador(), pool)...)
	rotas = append(rotas, chat.Rotas(usuarios.Validador(), pool, usuarios.Nomes)...)
	return append(rotas, chat.RotasPainel(usuarios.Validador(), pool, usuarios.Nomes, usuarios.IDsDaEquipe, hub)...)
}
