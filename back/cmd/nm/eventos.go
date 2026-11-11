package main

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/agente/processos"
	"github.com/Crud-Make/nm2/back/internal/agente/tarefas"
	"github.com/Crud-Make/nm2/back/internal/audiencia"
	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/funil"
	"github.com/Crud-Make/nm2/back/internal/orquestrador"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/processo"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// ligarEventos registra os jobs do barramento (spec 043), o Orquestrador (spec 044) e os agentes de Tarefas e de
// Processos (spec 045), os assinantes em job; automações e webhook assinam na transação, no módulo que publica.
// Também a limpeza de 30 dias dos pareceres do funil (spec 036), o fechamento diário das sprints (spec 055-J) e a
// purga diária da lixeira do ClickNM (spec 055-A2).
// Desligar um agente é tirar o Assinar dele (as tarefas já criadas ficam).
func ligarEventos(workers *river.Workers, pool *pgxpool.Pool, conversas *conversa.Modulo) []*river.PeriodicJob {
	river.AddWorker(workers, eventos.NewDistribuidor(pool))
	river.AddWorker(workers, eventos.NewEntregador(pool))
	river.AddWorker(workers, eventos.NewLimpador(pool))
	river.AddWorker(workers, orquestrador.NewLimpador(pool))
	river.AddWorker(workers, tarefa.NewCobrador(pool))
	river.AddWorker(workers, tarefa.NewFechadorDeSprints(pool))
	river.AddWorker(workers, tarefa.NewPurgadorDaLixeira(pool))
	river.AddWorker(workers, funil.NewLimpador(pool))
	eventos.Assinar(conversa.EventoMensagemRecebida, orquestrador.NomeAssinante, orquestrador.New(pool, conversas).Propor)
	agTarefas, agProcessos := tarefas.New(pool), processos.New(pool)
	eventos.Assinar(audiencia.EventoCadastrada, tarefas.AssinanteAudiencia, agTarefas.AudienciaCadastrada)
	eventos.Assinar(processo.EventoPrazoCriado, tarefas.AssinantePrazo, agTarefas.PrazoCriado)
	eventos.Assinar(processo.EventoProcessoParado, processos.AssinanteParado, agProcessos.ProcessoParado)
	eventos.Assinar(processo.EventoPrazoVencendo, processos.AssinanteVencendo, agProcessos.PrazoVencendo)
	return []*river.PeriodicJob{eventos.LimpezaPeriodica(), orquestrador.LimpezaPeriodica(), tarefa.CobrancaPeriodica(), funil.LimpezaPeriodica(),
		tarefa.FechamentoDeSprintsPeriodico(), tarefa.PurgaDaLixeiraPeriodica()}
}
