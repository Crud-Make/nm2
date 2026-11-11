package minutas

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// travarLote trava a linha do lote da minuta (se houver) antes de ela sair de gerando: duas minutas do mesmo lote
// terminando juntas esperam uma pela outra, e a segunda vê a primeira já fora de gerando.
func travarLote(ctx context.Context, q *db.Queries, tenant, minutaID pgtype.UUID) (pgtype.UUID, error) {
	mi, err := q.AcharMinuta(ctx, db.AcharMinutaParams{TenantID: tenant, ID: minutaID})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !mi.LoteID.Valid) {
		return pgtype.UUID{}, nil
	}
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("achar minuta: %w", err)
	}
	if _, err := q.TravarLote(ctx, db.TravarLoteParams{TenantID: tenant, ID: mi.LoteID}); err != nil {
		return pgtype.UUID{}, fmt.Errorf("travar lote: %w", err)
	}
	return mi.LoteID, nil
}

// fecharLote põe o lote em concluido quando nenhuma minuta dele está mais em gerando (a query confere).
func fecharLote(ctx context.Context, q *db.Queries, tenant, loteID pgtype.UUID) error {
	if !loteID.Valid {
		return nil
	}
	if _, err := q.ConcluirLote(ctx, db.ConcluirLoteParams{TenantID: tenant, ID: loteID}); err != nil {
		return fmt.Errorf("concluir lote: %w", err)
	}
	return nil
}
