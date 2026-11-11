package main

import (
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/automacao"
	"github.com/Crud-Make/nm2/back/internal/automacao/acao"
	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/usuario"
)

// montarAutomacao liga as regras (spec 018) à caixa, que manda as mensagens e guarda etiquetas e notas, e ao módulo
// usuario, que dá o nome de quem alterou a regra.
func montarAutomacao(pool *pgxpool.Pool, conversas *conversa.Modulo) (*automacao.Modulo, error) {
	m, err := automacao.New(pool, acao.New(pool, conversas), usuario.New(pool).Nomes)
	if err != nil {
		return nil, fmt.Errorf("montar automações: %w", err)
	}
	return m, nil
}

// ligarAutomacao registra os workers do motor e devolve os jobs periódicos dele.
func ligarAutomacao(workers *river.Workers, pool *pgxpool.Pool, m *automacao.Modulo) []*river.PeriodicJob {
	river.AddWorker(workers, automacao.NewDisparador(m))
	river.AddWorker(workers, automacao.NewExecutor(m))
	river.AddWorker(workers, automacao.NewVarredor(m))
	river.AddWorker(workers, automacao.NewRetomador(m))
	river.AddWorker(workers, automacao.NewLimpador(pool))
	return []*river.PeriodicJob{automacao.VarreduraPeriodica(), automacao.RetomadaPeriodica(), automacao.LimpezaPeriodica()}
}
