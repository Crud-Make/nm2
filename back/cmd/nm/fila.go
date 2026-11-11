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

	"github.com/Crud-Make/nm2/back/internal/agenda"
	"github.com/Crud-Make/nm2/back/internal/agente"
	"github.com/Crud-Make/nm2/back/internal/calculo"
	"github.com/Crud-Make/nm2/back/internal/captacao/webhook"
	"github.com/Crud-Make/nm2/back/internal/conhecimento"
	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/instagram"
	"github.com/Crud-Make/nm2/back/internal/ligacao"
	"github.com/Crud-Make/nm2/back/internal/midia"
	"github.com/Crud-Make/nm2/back/internal/minutas"
	"github.com/Crud-Make/nm2/back/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/back/internal/plataforma/config"
	"github.com/Crud-Make/nm2/back/internal/plataforma/transcricao"
	"github.com/Crud-Make/nm2/back/internal/processo"
	"github.com/Crud-Make/nm2/back/internal/producao"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
	"github.com/Crud-Make/nm2/back/internal/whatsapp"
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
	ligarMinutas(cfg, workers, pool, m)
	river.AddWorker(workers, conhecimento.NewIndexador(m.base))
	ligarRecrutamento(workers, pool, e, m)
	river.AddWorker(workers, ligacao.NovoOuvinte(m.ligacoes))
	email, periodicos, err := ligarLeituraEmail(cfg, pool, workers)
	if err != nil {
		return nil, err
	}
	river.AddWorker(workers, processo.NewAvisador(pool))
	river.AddWorker(workers, tarefa.NovoImportadorClickUp(pool, e.midias, e.cifra, clienteClickUp))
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

// ligarMinutas registra os jobs do MinutoNM: geração, extração, transcrição, revisão e a resposta do chat (spec 056);
// a transcrição usa a chave da OpenAI da Central (decisão 018, spec 025) dentro do teto de gasto (spec 023).
func ligarMinutas(cfg config.Config, workers *river.Workers, pool *pgxpool.Pool, m modulos) {
	m.minutas.LigarLegislacao(leitorArtigos(pool))
	river.AddWorker(workers, minutas.NewGerador(m.minutas))
	river.AddWorker(workers, minutas.NovoExtrator(m.arquivos))
	// Sem Client.Timeout: o prazo é por parte, pelo contexto (transcricao.PrazoChamada).
	river.AddWorker(workers, minutas.NovoTranscrevedor(m.arquivos, transcricao.NovoOpenAI(m.chaves.Fonte().De(chaves.OpenAI), &http.Client{}), minutas.Teto{
		Estourado: func(ctx context.Context, tenant pgtype.UUID) bool {
			return agente.TetoEstourado(ctx, pool, tenant, cfg.IATetoMensalDolares)
		},
		Somar: func(ctx context.Context, tenant pgtype.UUID, centavos float64) {
			agente.SomarGastoIA(ctx, pool, tenant, cfg.IATetoMensalDolares, centavos)
		},
	}))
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
