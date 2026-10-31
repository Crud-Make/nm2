package main

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
)

// ligarEventos registra os jobs do barramento (spec 043). O Entregador em job está pronto para o Orquestrador
// (decisão 017, item 2) e ainda não tem assinante; automações e webhook assinam na transação, no módulo que publica.
func ligarEventos(workers *river.Workers, pool *pgxpool.Pool) []*river.PeriodicJob {
	river.AddWorker(workers, eventos.NewDistribuidor(pool))
	river.AddWorker(workers, eventos.NewEntregador(pool))
	river.AddWorker(workers, eventos.NewLimpador(pool))
	return []*river.PeriodicJob{eventos.LimpezaPeriodica()}
}
