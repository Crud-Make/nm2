package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/painel"
	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// Bom dia do Caco (spec 093), com o modelo, o teto de gasto e a suspensão do Caco (decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return novoBomDia(d.cfg, d.pool, d.m, d.usuarios.Nomes).Rotas(d.usuarios.Validador())
	})
}

// novoBomDia também serve ao job das 07:00 e à ferramenta ler_bom_dia.
func novoBomDia(cfg config.Config, pool *pgxpool.Pool, m modulos, nomes painel.Nomes) *painel.Caco {
	teto := cfg.IATetoMensalDolares
	return &painel.Caco{
		Fontes: fontesBomDia{pool: pool}, Guarda: painel.GuardaNoBanco{Banco: pool}, Nomes: nomes, Modelo: m.modelo,
		TemChave: m.chaves.Fonte().De(chaves.Anthropic).Tem,
		Teto: func(ctx context.Context, q sessao.Identidade) bool {
			return agente.TetoEstourado(ctx, pool, q.TenantID, teto)
		},
		Suspenso: func(ctx context.Context, t pgtype.UUID) (bool, error) { return agente.CacoSuspenso(ctx, pool, t) },
		Somar: func(ctx context.Context, q sessao.Identidade, c float64) {
			agente.SomarGastoIA(ctx, pool, q.TenantID, teto, "bom_dia", c)
		},
	}
}

// ligarBomDia registra o job do Bom dia, de hora em hora a partir das 07:00 de São Paulo.
func ligarBomDia(cfg config.Config, workers *river.Workers, pool *pgxpool.Pool, m modulos) *river.PeriodicJob {
	river.AddWorker(workers, &painel.BomDiaJob{Caco: novoBomDia(cfg, pool, m, usuario.New(pool).Nomes),
		Tenants: func(ctx context.Context) ([]pgtype.UUID, error) { return agente.TenantsDoCacoAtivo(ctx, pool) }})
	return painel.BomDiaPeriodico()
}
