package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/painel"
	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Resumo Inteligente do Dia do Meu Painel, com o modelo e o teto de gasto da plataforma (decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return novoResumidor(d.cfg, d.pool, d.m, d.usuarios.Nomes).Rotas(d.usuarios.Validador())
	})
}

// novoResumidor também serve à ferramenta ler_resumo_do_dia do agente da equipe.
func novoResumidor(cfg config.Config, pool *pgxpool.Pool, m modulos, nomes painel.Nomes) *painel.Resumidor {
	teto := cfg.IATetoMensalDolares
	return &painel.Resumidor{
		Banco: pool, Nomes: nomes, Modelo: m.modelo,
		TemChave: m.chaves.Fonte().De(chaves.Anthropic).Tem,
		Teto: func(ctx context.Context, q sessao.Identidade) bool {
			return agente.TetoEstourado(ctx, pool, q.TenantID, teto)
		},
		Somar: func(ctx context.Context, q sessao.Identidade, c float64) {
			agente.SomarGastoIA(ctx, pool, q.TenantID, teto, "resumo_do_dia", c)
		},
	}
}
