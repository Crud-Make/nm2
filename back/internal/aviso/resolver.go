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

// Resolver fecha sozinho o aviso aberto de (tipo, refID) quando a causa some; sem aviso aberto, não faz nada.
func Resolver(ctx context.Context, d Transacional, tenantID pgtype.UUID, tipo Tipo, refID pgtype.UUID) error {
	var n int
	err := eventos.EmTransacao(ctx, d, func(tx pgx.Tx) error {
		rs, err := db.New(tx).ResolverAvisoPorRef(ctx, db.ResolverAvisoPorRefParams{TenantID: tenantID, Tipo: string(tipo), RefID: refID})
		if err != nil {
			return fmt.Errorf("resolver aviso: %w", err)
		}
		n = len(rs)
		return publicarResolvidos(ctx, tx, rs)
	})
	if err != nil {
		return err
	}
	if n > 0 {
		slog.InfoContext(ctx, string(EventoResolvido), "tipo", tipo, "automatico", true)
	}
	return nil
}
