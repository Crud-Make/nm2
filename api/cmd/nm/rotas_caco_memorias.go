package main

import (
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Memória contínua do Caco (spec 078): a tela "O que o Caco lembra" e o job que extrai memórias de cada resposta.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		n := orquestrador.NovasMemorias(d.pool, d.m.modelo, tetoInterno(d.cfg, d.pool), pessoasDoCaco(d.pool))
		eventos.Assinar(orquestrador.EventoPerguntaInterna, orquestrador.NomeAssinanteMemoria, n.Memorizar)
		return n.RotasMemoria(d.usuarios.Validador())
	})
}
