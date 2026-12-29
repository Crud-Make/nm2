package main

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente/processos"
	"github.com/Crud-Make/nm2/api/internal/agente/tarefas"
	"github.com/Crud-Make/nm2/api/internal/audiencia"
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/funil"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/proposta"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// ligarEventos registra os jobs do barramento (spec 043), as propostas ao cliente (spec 044), o Caco (spec 057) e os agentes de Tarefas e
// de Processos (spec 045), os assinantes em job; automações e webhook assinam na transação, no módulo que publica.
// Também a limpeza de 30 dias dos pareceres do funil (spec 036), o fechamento diário das sprints (spec 055-J) e a
// purga diária da lixeira do ClickNM (spec 055-A2).
// Desligar um agente é tirar o Assinar dele (as tarefas já criadas ficam).
func ligarEventos(cfg config.Config, workers *river.Workers, pool *pgxpool.Pool, m modulos) []*river.PeriodicJob {
	river.AddWorker(workers, eventos.NewDistribuidor(pool))
	river.AddWorker(workers, eventos.NewEntregador(pool))
	river.AddWorker(workers, eventos.NewLimpador(pool))
	river.AddWorker(workers, orquestrador.NewLimpador(pool))
	river.AddWorker(workers, proposta.NewLimpador(pool))
	river.AddWorker(workers, tarefa.NewCobrador(pool))
	river.AddWorker(workers, tarefa.NewFechadorDeSprints(pool))
	river.AddWorker(workers, tarefa.NewPurgadorDaLixeira(pool))
	river.AddWorker(workers, funil.NewLimpador(pool))
	eventos.Assinar(conversa.EventoMensagemRecebida, proposta.NomeAssinante, proposta.New(pool, m.conversas).Propor)
	eventos.Assinar(chat.EventoPerguntaAoAgente, orquestrador.NomeAssinanteInterno, montarInterno(cfg, pool, m).Responder)
	agTarefas, agProcessos := tarefas.New(pool), processos.New(pool)
	eventos.Assinar(audiencia.EventoCadastrada, tarefas.AssinanteAudiencia, agTarefas.AudienciaCadastrada)
	eventos.Assinar(processo.EventoPrazoCriado, tarefas.AssinantePrazo, agTarefas.PrazoCriado)
	eventos.Assinar(processo.EventoProcessoParado, processos.AssinanteParado, agProcessos.ProcessoParado)
	eventos.Assinar(processo.EventoPrazoVencendo, processos.AssinanteVencendo, agProcessos.PrazoVencendo)
	return []*river.PeriodicJob{eventos.LimpezaPeriodica(), orquestrador.LimpezaPeriodica(), proposta.LimpezaPeriodica(), tarefa.CobrancaPeriodica(), funil.LimpezaPeriodica(),
		tarefa.FechamentoDeSprintsPeriodico(), tarefa.PurgaDaLixeiraPeriodica()}
}
