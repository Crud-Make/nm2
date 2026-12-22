package main

import (
	"github.com/Crud-Make/nm2/api/internal/painel"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Informe da equipe no topo do Meu Painel, ranking e pendências por pessoa (spec 088, 095 e 096, decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return painel.RotasInformes(d.usuarios.Validador(), d.pool)
	})
}
