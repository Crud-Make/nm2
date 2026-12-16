package main

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente"
	cacoproativo "github.com/Crud-Make/nm2/api/internal/caco"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// ligarCaco registra a rodada do Caco (spec 078, "Agir sozinho") a cada 30 min, com o teto de IA do agente interno.
func ligarCaco(cfg config.Config, workers *river.Workers, pool *pgxpool.Pool, m modulos) *river.PeriodicJob {
	teto := tetoInterno(cfg, pool)
	river.AddWorker(workers, &cacoproativo.Rodada{Modelo: m.modelo, Portas: cacoproativo.Portas{
		Alvos:         agente.CacoAlvos(pool),
		Contexto:      contextoDoCaco(cfg, pool, m.agenda),
		Registrar:     agente.CacoRegistrar(pool),
		Executar:      agente.CacoExecutar(pool),
		Avisar:        agente.CacoAvisar(pool, usuario.New(pool).Nomes),
		TetoEstourado: teto.Estourado,
		SomarGasto:    teto.Somar,
	}})
	return cacoproativo.RodadaPeriodica()
}
