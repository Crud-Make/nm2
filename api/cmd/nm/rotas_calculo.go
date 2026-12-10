package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/calculo"
	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Leitura de documento do INSS (spec 035, parte 2): provedor da decisão 010, chave da Central (spec 025) e
// gasto no teto (spec 023). Os cálculos sem IA ficam em rotas_juridico.go (decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		l := &calculo.Leitor{
			Modelo:   d.m.modelo,
			TemChave: d.m.chaves.Fonte().De(chaves.Anthropic).Tem,
			Teto: calculo.Teto{
				Estourado: func(ctx context.Context, tenant pgtype.UUID) bool {
					return agente.TetoEstourado(ctx, d.pool, tenant, d.cfg.IATetoMensalDolares)
				},
				Somar: func(ctx context.Context, tenant pgtype.UUID, centavos float64) {
					agente.SomarGastoIA(ctx, d.pool, tenant, d.cfg.IATetoMensalDolares, "calculo", centavos)
				},
			},
		}
		return l.Rotas(d.usuarios.Validador())
	})
}
