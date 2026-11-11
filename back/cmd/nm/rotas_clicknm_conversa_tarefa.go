package main

import (
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// Conversa e ligações da tarefa do ClickNM: comentários, reações, anexos, atividade, dependências, relações e o lote
// (spec 055-B, decisão 020); o arquivo do anexo fica no midia.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return tarefa.RotasClickNMConversa(d.usuarios.Validador(), d.pool, tarefa.Donos{Nomes: d.usuarios.Nomes}, d.e.midias)
	})
}
