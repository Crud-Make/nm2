package aviso

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/aviso/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// ResolverLote fecha sozinho, numa ida ao banco, os avisos abertos de um tipo para várias referências.
func ResolverLote(ctx context.Context, d Transacional, tenantID pgtype.UUID, tipo Tipo, refIDs []pgtype.UUID) error {
	if len(refIDs) == 0 {
		return nil
	}
	var n int
	err := eventos.EmTransacao(ctx, d, func(tx pgx.Tx) error {
		rs, err := db.New(tx).ResolverAvisosPorRefs(ctx, db.ResolverAvisosPorRefsParams{TenantID: tenantID, Tipo: string(tipo), RefIds: refIDs})
		if err != nil {
			return fmt.Errorf("resolver avisos em lote: %w", err)
		}
		n = len(rs)
		return publicarResolvidos(ctx, tx, rs)
	})
	if err != nil {
		return err
	}
	if n > 0 {
		slog.InfoContext(ctx, string(EventoResolvido), "tipo", tipo, "quantidade", n, "automatico", true)
	}
	return nil
}
