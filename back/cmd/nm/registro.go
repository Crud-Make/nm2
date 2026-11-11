package main

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/plataforma/config"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/usuario"
)

// dependencias é o que montarServidor entrega a cada arquivo rotas_<modulo>.go (decisão 020).
type dependencias struct {
	ctx      context.Context // cancelado no SIGTERM: fecha os streams de /v1/eventos
	cfg      config.Config
	pool     *pgxpool.Pool
	fila     *river.Client[pgx.Tx]
	usuarios *usuario.Modulo
	e        envio
	m        modulos
}

// montadorDeRotas devolve as rotas de um módulo a partir das dependências montadas no servir.
type montadorDeRotas func(d dependencias) []rota.Rota

// registro guarda os montadores que cada rotas_<modulo>.go registra no init. A ordem não importa: o mux casa por
// método e caminho, e caminho repetido derruba o servidor na subida (decisão 020).
var registro []montadorDeRotas

// registrar é chamado só no init de um arquivo rotas_<modulo>.go; feature nova cria arquivo, não edita main.go.
func registrar(m montadorDeRotas) { registro = append(registro, m) }

// rotasDoRegistro percorre o registro com as dependências do servir.
func rotasDoRegistro(d dependencias) []rota.Rota {
	var todas []rota.Rota
	for _, montar := range registro {
		todas = append(todas, montar(d)...)
	}
	return todas
}
