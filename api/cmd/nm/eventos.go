package main

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
)

// ligarEventos registra os jobs do barramento (spec 043) e o Orquestrador, único assinante em job (spec 044);
// automações e webhook assinam na transação, no módulo que publica. Desligar o Orquestrador é tirar o Assinar.
func ligarEventos(workers *river.Workers, pool *pgxpool.Pool, conversas *conversa.Modulo) []*river.PeriodicJob {
	river.AddWorker(workers, eventos.NewDistribuidor(pool))
	river.AddWorker(workers, eventos.NewEntregador(pool))
	river.AddWorker(workers, eventos.NewLimpador(pool))
	river.AddWorker(workers, orquestrador.NewLimpador(pool))
	eventos.Assinar(conversa.EventoMensagemRecebida, orquestrador.NomeAssinante, orquestrador.New(pool, conversas).Propor)
	return []*river.PeriodicJob{eventos.LimpezaPeriodica(), orquestrador.LimpezaPeriodica()}
}
