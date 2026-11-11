package main

import (
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
	"github.com/Crud-Make/nm2/back/internal/tarefa/clickup"
)

// clienteClickUp fala com a API oficial do ClickUp com o token da importação (spec 055-K).
func clienteClickUp(token string) *clickup.Cliente { return clickup.Novo(clickup.BaseOficial, token) }

// Importar do ClickUp: as rotas da importação; o job tarefa.importar_clickup é registrado no montarFila (spec 055-K).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return tarefa.RotasClickNMImportacoes(d.usuarios.Validador(), tarefa.Importacoes{
			Banco: d.pool, Fila: d.fila, Cifra: d.e.cifra, Cliente: clienteClickUp,
		})
	})
}
