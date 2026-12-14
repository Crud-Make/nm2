package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/bi"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Leitura da semana do BI (decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return montarBI(d.cfg, d.pool, d.m.modelo).Rotas(d.usuarios.Validador())
	})
}

// montarBI liga a leitura da semana (spec 039-A) ao provedor do agente (decisão 010, chave da spec 025) e ao teto de
// gasto do escritório (spec 023), que o módulo agente guarda.
func montarBI(cfg config.Config, pool *pgxpool.Pool, modelo ia.Modelo) *bi.Modulo {
	return bi.New(pool, modelo, bi.Teto{
		Estourado: func(ctx context.Context, tenant pgtype.UUID) bool {
			return agente.TetoEstourado(ctx, pool, tenant, cfg.IATetoMensalDolares)
		},
		Somar: func(ctx context.Context, tenant pgtype.UUID, centavos float64) {
			agente.SomarGastoIA(ctx, pool, tenant, cfg.IATetoMensalDolares, "bi", centavos)
		},
	})
}

// ligarBI registra o job le-conversas (spec 039-B), com o mesmo provedor e o mesmo teto da leitura da semana.
func ligarBI(cfg config.Config, workers *river.Workers, pool *pgxpool.Pool, modelo ia.Modelo) *river.PeriodicJob {
	river.AddWorker(workers, bi.NewLeitorDeConversas(montarBI(cfg, pool, modelo)))
	return bi.LeituraPeriodica()
}
