package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/audiencia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

// IA do processo e da audiência (spec 055): provedor da decisão 010, chave da Central (spec 025) e gasto no teto
// (spec 023). As rotas sem IA ficam em rotas_juridico.go (decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		a := &processo.Assistente{
			Modelo:   d.m.modelo,
			TemChave: d.m.chaves.Fonte().De(chaves.Anthropic).Tem,
			Teto: processo.Teto{
				Estourado: func(ctx context.Context, tenant pgtype.UUID) bool {
					return agente.TetoEstourado(ctx, d.pool, tenant, d.cfg.IATetoMensalDolares)
				},
				Somar: func(ctx context.Context, tenant pgtype.UUID, centavos float64) {
					agente.SomarGastoIA(ctx, d.pool, tenant, d.cfg.IATetoMensalDolares, "ia_processo", centavos)
				},
			},
		}
		v := d.usuarios.Validador()
		return append(processo.RotasIA(v, d.pool, a), audiencia.RotasIA(v, d.pool, a)...)
	})
}
