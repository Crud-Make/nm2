package controladoria

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
)

// ResolverPendenciaDoCaco marca resolvida a pendência que o Caco abriu e o Desfazer da ação dele retirou (spec 078).
func ResolverPendenciaDoCaco(ctx context.Context, b Transacional, tenant, cliente, id pgtype.UUID) error {
	n, err := db.New(b).ResolverPendencia(ctx, db.ResolverPendenciaParams{TenantID: tenant, ClienteID: cliente, ID: id})
	if err != nil {
		return fmt.Errorf("resolver pendencia do caco: %w", err)
	}
	if n == 0 {
		return nil
	}
	return registrarHistorico(ctx, b, tenant, cliente, Autor{Caco: true}, "pendencia_resolvida", nil, map[string]string{"id": id.String()})
}
