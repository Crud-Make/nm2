package main

import (
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Formulários do ClickNM: as rotas do gestor e a página pública /v1/publico/formulario/{token} (spec 055-F, decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return tarefa.RotasClickNMFormularios(d.usuarios.Validador(), d.pool)
	})
}
