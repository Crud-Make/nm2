package aviso

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/aviso/internal/db"
)

// Resolver fecha sozinho o aviso aberto de (tipo, refID) quando a causa some; sem aviso aberto, não faz nada.
func Resolver(ctx context.Context, d DBTX, tenantID pgtype.UUID, tipo Tipo, refID pgtype.UUID) error {
	n, err := db.New(d).ResolverAvisoPorRef(ctx, db.ResolverAvisoPorRefParams{TenantID: tenantID, Tipo: string(tipo), RefID: refID})
	if err != nil {
		return fmt.Errorf("resolver aviso: %w", err)
	}
	if n > 0 {
		slog.InfoContext(ctx, "aviso.resolvido.v1", "tipo", tipo, "automatico", true)
	}
	return nil
}
