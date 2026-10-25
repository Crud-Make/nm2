package aviso

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/aviso/internal/db"
)

// ResolverLote fecha sozinho, numa ida ao banco, os avisos abertos de um tipo para várias referências.
func ResolverLote(ctx context.Context, d DBTX, tenantID pgtype.UUID, tipo Tipo, refIDs []pgtype.UUID) error {
	if len(refIDs) == 0 {
		return nil
	}
	n, err := db.New(d).ResolverAvisosPorRefs(ctx, db.ResolverAvisosPorRefsParams{TenantID: tenantID, Tipo: string(tipo), RefIds: refIDs})
	if err != nil {
		return fmt.Errorf("resolver avisos em lote: %w", err)
	}
	if n > 0 {
		slog.InfoContext(ctx, "aviso.resolvido.v1", "tipo", tipo, "quantidade", n, "automatico", true)
	}
	return nil
}
