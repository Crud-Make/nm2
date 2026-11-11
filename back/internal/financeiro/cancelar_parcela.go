package financeiro

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// CancelarParcela cancela a parcela aberta sem apagar (item 8); paga é 409 e já cancelada devolve sem mudar.
func CancelarParcela(ctx context.Context, b Transacional, quem sessao.Identidade, id pgtype.UUID) (Honorario, error) {
	return mudarParcela(ctx, b, quem.TenantID, id, func(ctx context.Context, _ pgx.Tx, q *db.Queries) error {
		n, err := q.CancelarParcela(ctx, db.CancelarParcelaParams{TenantID: quem.TenantID, ID: id})
		if err != nil {
			return fmt.Errorf("cancelar parcela: %w", err)
		}
		if n > 0 {
			return nil
		}
		s, err := q.SituacaoDaParcela(ctx, db.SituacaoDaParcelaParams{TenantID: quem.TenantID, ID: id})
		if err != nil {
			return fmt.Errorf("situação da parcela: %w", err)
		}
		if s == "paga" {
			return &ErrSituacao{"Parcela paga não pode ser cancelada"}
		}
		return nil
	})
}

func cancelarParcelaHTTP(b Transacional) http.HandlerFunc {
	return parcelaHTTP(b, "cancelar parcela", CancelarParcela)
}
