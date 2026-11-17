package main

import (
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Conversa da pessoa com o agente da equipe (spec 057), registrada à parte (decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return chat.RotasAgente(d.usuarios.Validador(), d.pool, d.usuarios.Nomes)
	})
}
