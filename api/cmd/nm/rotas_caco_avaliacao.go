package main

import "github.com/Crud-Make/nm2/api/internal/plataforma/rota"

// Avaliação (👍/👎) das respostas do Caco no chat; o 👎 com motivo vira correção na memória dele.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return montarInterno(d.cfg, d.pool, d.m).RotasAvaliacao(d.usuarios.Validador())
	})
}
