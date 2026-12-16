package main

import (
	"github.com/Crud-Make/nm2/api/internal/custos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Custos da plataforma: consumo da IA, custos lançados e cartões da conta (decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return custos.Rotas(d.usuarios.Validador(), d.pool, d.cfg.IATetoMensalDolares)
	})
}
