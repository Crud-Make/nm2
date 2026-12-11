package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Resumo de IA do painel do ClickNM (spec 055-I), com o provedor do agente e o teto de gasto do escritório (spec 023).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		r := tarefa.ResumoIA{
			Modelo: d.m.modelo,
			Estourado: func(ctx context.Context, tenant pgtype.UUID) bool {
				return agente.TetoEstourado(ctx, d.pool, tenant, d.cfg.IATetoMensalDolares)
			},
			Somar: func(ctx context.Context, tenant pgtype.UUID, centavos float64) {
				agente.SomarGastoIA(ctx, d.pool, tenant, d.cfg.IATetoMensalDolares, "resumo_painel", centavos)
			},
		}
		return tarefa.RotasClickNMPaineisResumo(d.usuarios.Validador(), d.pool, tarefa.Donos{Nomes: d.usuarios.Nomes}, r)
	})
}
