package main

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
)

// ligarEventos registra os jobs do barramento (spec 043). Os assinantes em job entram aqui com eventos.Assinar,
// antes de a fila subir; automações e webhook assinam na transação, no módulo que publica.
func ligarEventos(workers *river.Workers, pool *pgxpool.Pool) []*river.PeriodicJob {
	river.AddWorker(workers, eventos.NewDistribuidor(pool))
	river.AddWorker(workers, eventos.NewEntregador(pool))
	river.AddWorker(workers, eventos.NewLimpador(pool))
	return []*river.PeriodicJob{eventos.LimpezaPeriodica()}
}
