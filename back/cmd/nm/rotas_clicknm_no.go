package main

import (
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// Funções ligáveis, arquivar, lixeira, duplicar e templates de estrutura do ClickNM (spec 055-A2, decisão 020); o
// job tarefa.purgar_lixeira é registrado no ligarEventos.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return tarefa.RotasClickNMNo(d.usuarios.Validador(), d.pool)
	})
}
