package main

import (
	"github.com/Crud-Make/nm2/api/internal/plataforma/errosfront"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// POST /v1/erros-front: o erro do navegador vira linha de log (handler em internal/plataforma/errosfront).
func init() {
	registrar(func(d dependencias) []rota.Rota { return errosfront.Rotas(d.usuarios.Validador()) })
}
