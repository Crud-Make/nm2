package main

import (
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

func init() {
	registrar(func(d dependencias) []rota.Rota {
		return controladoria.RotasPasta077(d.usuarios.Validador(), d.pool, d.e.midias, d.m.base)
	})
}
