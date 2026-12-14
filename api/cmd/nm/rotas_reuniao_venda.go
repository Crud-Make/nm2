package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/reuniaovenda"
)

// Reunião de venda do contato, com o modelo e o teto de gasto da plataforma (decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return reuniaovenda.Rotas(d.usuarios.Validador(), d.pool, novoAnalisadorVenda(d.cfg, d.pool, d.m), d.cfg.SonioxAPIKey)
	})
}

// novoAnalisadorVenda também serve à ferramenta analisar_reuniao_venda do agente Comercial.
func novoAnalisadorVenda(cfg config.Config, pool *pgxpool.Pool, m modulos) *reuniaovenda.Analisador {
	teto := cfg.IATetoMensalDolares
	return &reuniaovenda.Analisador{
		Banco: pool, Modelo: m.modelo,
		TemChave: m.chaves.Fonte().De(chaves.Anthropic).Tem,
		Teto: func(ctx context.Context, q sessao.Identidade) bool {
			return agente.TetoEstourado(ctx, pool, q.TenantID, teto)
		},
		Somar: func(ctx context.Context, q sessao.Identidade, c float64) {
			agente.SomarGastoIA(ctx, pool, q.TenantID, teto, "reuniao_venda", c)
		},
	}
}
