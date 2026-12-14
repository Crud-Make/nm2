package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/financeiro"
	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
)

// ligarComprovantes registra o job ler-comprovantes (spec 038-D, item 23): provedor da decisão 010, chave da Central
// (spec 025), teto do mês (spec 023) e o arquivo pelo módulo midia.
func ligarComprovantes(cfg config.Config, workers *river.Workers, pool *pgxpool.Pool, e envio, m modulos) *river.PeriodicJob {
	river.AddWorker(workers, financeiro.NewLeitorDeComprovantes(pool, financeiro.LeituraIA{
		Modelo:   m.modelo,
		TemChave: m.chaves.Fonte().De(chaves.Anthropic).Tem,
		Estourado: func(ctx context.Context, tenant pgtype.UUID) bool {
			return agente.TetoEstourado(ctx, pool, tenant, cfg.IATetoMensalDolares)
		},
		Somar: func(ctx context.Context, tenant pgtype.UUID, centavos float64) {
			agente.SomarGastoIA(ctx, pool, tenant, cfg.IATetoMensalDolares, "comprovantes", centavos)
		},
		Arquivos: e.midias,
	}))
	return financeiro.LeituraPeriodica()
}
