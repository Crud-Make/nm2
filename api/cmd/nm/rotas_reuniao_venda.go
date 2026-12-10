package main

import (
	"context"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/reuniaovenda"
)

// Reunião de venda do contato, com o modelo e o teto de gasto da plataforma (decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		teto := d.cfg.IATetoMensalDolares
		a := &reuniaovenda.Analisador{
			Banco: d.pool, Modelo: d.m.modelo,
			TemChave: d.m.chaves.Fonte().De(chaves.Anthropic).Tem,
			Teto: func(ctx context.Context, q sessao.Identidade) bool {
				return agente.TetoEstourado(ctx, d.pool, q.TenantID, teto)
			},
			Somar: func(ctx context.Context, q sessao.Identidade, c float64) {
				agente.SomarGastoIA(ctx, d.pool, q.TenantID, teto, "reuniao_venda", c)
			},
		}
		return reuniaovenda.Rotas(d.usuarios.Validador(), d.pool, a)
	})
}
