package main

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// ligarCacoAvisos registra o aviso diário do Caco (prazos, parados e pendências por responsável), de hora em hora.
func ligarCacoAvisos(workers *river.Workers, pool *pgxpool.Pool) *river.PeriodicJob {
	river.AddWorker(workers, &agente.CacoAvisos{Pool: pool, Nomes: usuario.New(pool).Nomes})
	return agente.CacoAvisosPeriodico()
}
