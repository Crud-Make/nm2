package main

import (
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Resumo da ligação por voz ao vivo: o fim da ligação publica o evento e o job grava o resumo e as pendências.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		n := orquestrador.NovasMemorias(d.pool, d.m.modelo, tetoInterno(d.cfg, d.pool), pessoasDoCaco(d.pool))
		eventos.Assinar(orquestrador.EventoVozEncerrada, orquestrador.NomeAssinanteResumoVoz, n.ResumirVoz)
		return n.RotaVozEncerrada(d.usuarios.Validador())
	})
}
