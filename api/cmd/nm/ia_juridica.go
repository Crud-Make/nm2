package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/producao"
)

// montarIAJuridica liga a IA Jurídica (spec 034-C) ao provedor (decisão 010), ao teto (spec 023) e à
// anonimização das minutas (spec 019, itens 7 e 14).
func montarIAJuridica(cfg config.Config, pool *pgxpool.Pool, m modulos) *producao.IAJuridica {
	return &producao.IAJuridica{
		Modelo:   m.modelo,
		TemChave: m.chaves.Fonte().De(chaves.Anthropic).Tem,
		Teto: producao.Teto{
			Estourado: func(ctx context.Context, tenant pgtype.UUID) bool {
				return agente.TetoEstourado(ctx, pool, tenant, cfg.IATetoMensalDolares)
			},
			Somar: func(ctx context.Context, tenant pgtype.UUID, centavos float64) {
				agente.SomarGastoIA(ctx, pool, tenant, cfg.IATetoMensalDolares, centavos)
			},
		},
		Tarja: func() producao.Tarjador { return minutas.NovaTarja() },
	}
}
