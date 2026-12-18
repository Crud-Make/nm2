package main

import (
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Registro das ferramentas que o Caco de fato executou, para o admin (spec 089, decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return orquestrador.RotasConsultas(d.usuarios.Validador(), d.pool)
	})
}
