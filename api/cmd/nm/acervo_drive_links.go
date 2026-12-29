package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
)

// comLinksDoDrive põe nos trechos o caminho e o link que o módulo conhecimento achou no Drive (spec 089, item 3).
func comLinksDoDrive(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, ts []acervo.Trecho) error {
	fontes := make([]string, len(ts))
	for i, t := range ts {
		fontes[i] = t.Fonte
	}
	origens, err := conhecimento.OrigensNoDrive(ctx, pool, tenant, fontes)
	if err != nil {
		return err
	}
	for i := range ts {
		if o, ok := origens[ts[i].Fonte]; ok {
			ts[i].Caminho, ts[i].Link = o.Caminho, o.Link
		}
	}
	return nil
}
