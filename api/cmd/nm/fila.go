package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/agenda"
	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/calculo"
	"github.com/Crud-Make/nm2/api/internal/captacao/webhook"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/instagram"
	"github.com/Crud-Make/nm2/api/internal/ligacao"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/transcricao"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/producao"
	"github.com/Crud-Make/nm2/api/internal/whatsapp"
)

// filas são as que este processo trabalha; job posto numa fila de fora daqui não roda nunca.
var filas = map[string]river.QueueConfig{
	river.QueueDefault:       {MaxWorkers: 10},
	webhook.Fila:             {MaxWorkers: 5},
	equipe.FilaDemorada:      {MaxWorkers: 3},
	conhecimento.FilaIndexar: {MaxWorkers: 3},
}

// montarFila registra os workers e os jobs periódicos e liga a fila aos módulos que enfileiram.
func montarFila(cfg config.Config, pool *pgxpool.Pool, e envio, m modulos) (*river.Client[pgx.Tx], error) {
	workers := river.NewWorkers()
	river.AddWorker(workers, midia.NewBaixador(e.midias, e.wa.Token, e.ev.Baixar))
	river.AddWorker(workers, whatsapp.NewProcessador(pool))
	river.AddWorker(workers, instagram.NewProcessador(pool))
	river.AddWorker(workers, conversa.NewFalhadorDePresas(pool))
	river.AddWorker(workers, whatsapp.NewSincronizador(e.templates))
	river.AddWorker(workers, webhook.NewEntregador(e.webhooks))
	river.AddWorker(workers, webhook.NewLimpador(pool))
	ligarAgentes(cfg, workers, pool, e, m)
	river.AddWorker(workers, agenda.NovaConfirmadora(pool, confirmadorAgenda{pool: pool, conversas: m.conversas, templates: e.templates}))
	ligarMinutas(cfg, workers, pool, m)
	refragmentar := ligarConhecimento(workers, m.base)
	ligarRecrutamento(workers, pool, e, m)
	ligarDemorada(cfg, workers, pool, m)
	river.AddWorker(workers, ligacao.NovoOuvinte(m.ligacoes))
	email, periodicos, err := ligarLeituraEmail(cfg, pool, workers, m.base, e.midias)
	if err != nil {
		return nil, err
	}
	river.AddWorker(workers, processo.NewAvisador(pool))
	river.AddWorker(workers, importadorClickUp(pool, e, m))
	river.AddWorker(workers, producao.NovoCarregador(pool, producao.Fonte{Client: producao.ClientePlanalto()}, embedderDaPlataforma(m.chaves.Fonte())))
	river.AddWorker(workers, calculo.NewImportador(pool, calculo.Bacen{URL: calculo.URLBacen, Client: http.DefaultClient}))
	periodicos = append(periodicos, conversa.PresasPeriodico(), whatsapp.SincronizarPeriodico(), webhook.LimpezaPeriodica(),
		processo.AvisoPeriodico(), agente.CobrancaPeriodica(), agente.AvisoDeRascunhosPeriodico(), calculo.ImportacaoPeriodica(), ligarBI(cfg, workers, pool, m.modelo))
	periodicos = append(append(periodicos, ligarComprovantes(cfg, workers, pool, e, m)), producao.CargasPeriodicas()...)
	periodicos = append(periodicos, append(ligarAutomacao(workers, pool, m.automacao), ligarEventos(cfg, workers, pool, m)...)...)
	periodicos = append(periodicos, append(ligarDrive(cfg, pool, workers, m.base), refragmentar)...)
	periodicos = append(periodicos, ligarCaco(cfg, workers, pool, m))
	periodicos = append(periodicos, ligarCacoDocumentos(cfg, workers, pool, m, e.midias), ligarCacoAvisos(workers, pool), ligarBomDia(cfg, workers, pool, m))
	fila, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Queues:       filas,
		Workers:      workers,
		PeriodicJobs: periodicos,
		// O padrão do River (1 min) é menor que uma chamada ao modelo e cortava revisão de peça, prazos e a rodada do Caco.
		JobTimeout: 2 * ia.PrazoChamada,
	})
	if err != nil {
		return nil, fmt.Errorf("criar fila: %w", err)
	}
	if email != nil {
		email.LigarFila(fila)
	}
	ligarNaFila(cfg, fila, m)
	return fila, nil
}

// ligarMinutas registra os jobs do MinutoNM: geração, extração, transcrição, revisão e a resposta do chat (spec 056);
// a transcrição usa a chave da OpenAI da Central (decisão 018, spec 025) dentro do teto de gasto (spec 023).
func ligarMinutas(cfg config.Config, workers *river.Workers, pool *pgxpool.Pool, m modulos) {
	m.minutas.LigarLegislacao(leitorArtigos(pool))
	m.minutas.LigarTeto(minutas.Teto{ // consenso (spec 066-C)
		Estourado: func(ctx context.Context, tenant pgtype.UUID) bool {
			return agente.TetoEstourado(ctx, pool, tenant, cfg.IATetoMensalDolares)
		},
		Somar: func(ctx context.Context, tenant pgtype.UUID, centavos float64) {
			agente.SomarGastoIA(ctx, pool, tenant, cfg.IATetoMensalDolares, "minutas", centavos)
		},
	})
	river.AddWorker(workers, minutas.NewGerador(m.minutas))
	river.AddWorker(workers, minutas.NovoExtrator(m.arquivos))
	// Sem Client.Timeout: o prazo é por parte, pelo contexto (transcricao.PrazoChamada).
	river.AddWorker(workers, minutas.NovoTranscrevedor(m.arquivos, transcricao.NovoOpenAI(m.chaves.Fonte().De(chaves.OpenAI), &http.Client{}), minutas.Teto{
		Estourado: func(ctx context.Context, tenant pgtype.UUID) bool {
			return agente.TetoEstourado(ctx, pool, tenant, cfg.IATetoMensalDolares)
		},
		Somar: func(ctx context.Context, tenant pgtype.UUID, centavos float64) {
			agente.SomarGastoIA(ctx, pool, tenant, cfg.IATetoMensalDolares, "transcricao", centavos)
		},
	}))
	river.AddWorker(workers, minutas.NewRevisor(m.minutas))
	river.AddWorker(workers, minutas.NewRespondedor(m.minutas))
	m.minutas.LigarPesquisaProfunda(buscasPesquisa(cfg, pool, m.base))
	river.AddWorker(workers, minutas.NewPesquisador(m.minutas))
}

// ligarNaFila entrega a fila aos módulos que enfileiram: o worker nasce antes do cliente do River.
func ligarNaFila(cfg config.Config, fila *river.Client[pgx.Tx], m modulos) {
	m.minutas.LigarFila(fila)
	m.agenda.LigarAgendamento(cfg.APIURLPublica, fila)
	m.base.LigarFila(fila)
	m.recrutamento.LigarFila(fila)
	m.ligacoes.LigarFila(fila)
}

// ligarConhecimento liga a indexação e a reindexação das fontes no fragmentador antigo (spec 091, item 9; spec 105).
func ligarConhecimento(workers *river.Workers, base *conhecimento.Servico) *river.PeriodicJob {
	river.AddWorker(workers, conhecimento.NewIndexador(base))
	river.AddWorker(workers, conhecimento.NewRefragmentador(base))
	return conhecimento.RefragmentarPeriodico()
}
