package main

import (
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/agenda"
	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/calculo"
	"github.com/Crud-Make/nm2/api/internal/captacao/webhook"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/instagram"
	"github.com/Crud-Make/nm2/api/internal/ligacao"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/producao"
	"github.com/Crud-Make/nm2/api/internal/whatsapp"
)

// montarFila registra os workers e os jobs periódicos e liga a fila aos módulos que enfileiram.
func montarFila(cfg config.Config, pool *pgxpool.Pool, e envio, m modulos) (*river.Client[pgx.Tx], error) {
	workers := river.NewWorkers()
	river.AddWorker(workers, midia.NewBaixador(e.midias, e.wa.Token))
	river.AddWorker(workers, whatsapp.NewProcessador(pool))
	river.AddWorker(workers, instagram.NewProcessador(pool))
	river.AddWorker(workers, conversa.NewFalhadorDePresas(pool))
	river.AddWorker(workers, whatsapp.NewSincronizador(e.templates))
	river.AddWorker(workers, webhook.NewEntregador(e.webhooks))
	river.AddWorker(workers, webhook.NewLimpador(pool))
	ligarAgentes(cfg, workers, pool, e, m)
	river.AddWorker(workers, agenda.NovaConfirmadora(pool, confirmadorAgenda{pool: pool, conversas: m.conversas, templates: e.templates}))
	ligarMinutas(workers, m)
	river.AddWorker(workers, conhecimento.NewIndexador(m.base))
	ligarRecrutamento(workers, pool, e, m)
	river.AddWorker(workers, ligacao.NovoOuvinte(m.ligacoes))
	email, periodicos, err := ligarLeituraEmail(cfg, pool, workers)
	if err != nil {
		return nil, err
	}
	river.AddWorker(workers, processo.NewAvisador(pool))
	river.AddWorker(workers, producao.NovoCarregador(pool, producao.Fonte{Client: producao.ClientePlanalto()}, embedderDaPlataforma(m.chaves.Fonte())))
	river.AddWorker(workers, calculo.NewImportador(pool, calculo.Bacen{URL: calculo.URLBacen, Client: http.DefaultClient}))
	periodicos = append(periodicos, conversa.PresasPeriodico(), whatsapp.SincronizarPeriodico(), webhook.LimpezaPeriodica(),
		processo.AvisoPeriodico(), agente.CobrancaPeriodica(), agente.AvisoDeRascunhosPeriodico(), calculo.ImportacaoPeriodica(), ligarBI(cfg, workers, pool, m.modelo))
	periodicos = append(append(periodicos, ligarComprovantes(cfg, workers, pool, e, m)), producao.CargasPeriodicas()...)
	periodicos = append(periodicos, append(ligarAutomacao(workers, pool, m.automacao), ligarEventos(workers, pool, m.conversas)...)...)
	fila, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Queues:       map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 10}, webhook.Fila: {MaxWorkers: 5}},
		Workers:      workers,
		PeriodicJobs: periodicos,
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

// ligarMinutas registra os jobs do MinutoNM: geração, extração, revisão e a resposta do chat (spec 056-A2).
func ligarMinutas(workers *river.Workers, m modulos) {
	river.AddWorker(workers, minutas.NewGerador(m.minutas))
	river.AddWorker(workers, minutas.NovoExtrator(m.arquivos))
	river.AddWorker(workers, minutas.NewRevisor(m.minutas))
	river.AddWorker(workers, minutas.NewRespondedor(m.minutas))
}

// ligarNaFila entrega a fila aos módulos que enfileiram: o worker nasce antes do cliente do River.
func ligarNaFila(cfg config.Config, fila *river.Client[pgx.Tx], m modulos) {
	m.minutas.LigarFila(fila)
	m.agenda.LigarAgendamento(cfg.APIURLPublica, fila)
	m.base.LigarFila(fila)
	m.recrutamento.LigarFila(fila)
	m.ligacoes.LigarFila(fila)
}
