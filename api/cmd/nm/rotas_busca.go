package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/busca"
	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Busca global da barra do topo (spec 056, decisão 020), com o teto da IA da spec 023.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		b := &busca.Busca{Pool: d.pool}
		inv := &busca.Investigador{
			Busca: b, Modelo: d.m.modelo, TemChave: d.m.chaves.Fonte().De(chaves.Anthropic).Tem,
			Teto: busca.Teto{
				Estourado: func(ctx context.Context, tenant pgtype.UUID) bool {
					return agente.TetoEstourado(ctx, d.pool, tenant, d.cfg.IATetoMensalDolares)
				},
				Somar: func(ctx context.Context, tenant pgtype.UUID, centavos float64) {
					agente.SomarGastoIA(ctx, d.pool, tenant, d.cfg.IATetoMensalDolares, "busca", centavos)
				},
			},
		}
		return busca.Rotas(d.usuarios.Validador(), b, inv)
	})
}
