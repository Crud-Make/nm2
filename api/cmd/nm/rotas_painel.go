package main

import (
	"context"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/painel"
	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Resumo Inteligente do Dia do Meu Painel, com o modelo e o teto de gasto da plataforma (decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		teto := d.cfg.IATetoMensalDolares
		s := &painel.Resumidor{
			Banco: d.pool, Nomes: d.usuarios.Nomes, Modelo: d.m.modelo,
			TemChave: d.m.chaves.Fonte().De(chaves.Anthropic).Tem,
			Teto: func(ctx context.Context, q sessao.Identidade) bool {
				return agente.TetoEstourado(ctx, d.pool, q.TenantID, teto)
			},
			Somar: func(ctx context.Context, q sessao.Identidade, c float64) {
				agente.SomarGastoIA(ctx, d.pool, q.TenantID, teto, "resumo_do_dia", c)
			},
		}
		return s.Rotas(d.usuarios.Validador())
	})
}
