package main

import (
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Respostas rápidas da caixa (spec 059, decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return conversa.RotasRespostasRapidas(d.usuarios.Validador(), d.pool)
	})
}
