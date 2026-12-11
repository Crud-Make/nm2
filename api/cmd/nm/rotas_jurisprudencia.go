package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Jurisprudência do MinutoNM (spec 066-A), com o teto e o gasto de IA do escritório (decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		teto := d.cfg.IATetoMensalDolares
		return d.m.minutas.RotasJurisprudencia(d.usuarios.Validador(), minutas.Gasto{
			Estourado: func(ctx context.Context, t pgtype.UUID) bool { return agente.TetoEstourado(ctx, d.pool, t, teto) },
			Somar: func(ctx context.Context, t pgtype.UUID, c float64) {
				agente.SomarGastoIA(ctx, d.pool, t, teto, "jurisprudencia", c)
			},
		})
	})
}
