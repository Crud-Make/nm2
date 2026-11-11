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

// Reabrir desfaz a baixa: a parcela paga volta a aberta e o honorário quitado volta a ativo (item 7).
func Reabrir(ctx context.Context, b Transacional, quem sessao.Identidade, id pgtype.UUID) (Honorario, error) {
	return mudarParcela(ctx, b, quem.TenantID, id, func(ctx context.Context, _ pgx.Tx, q *db.Queries) error {
		n, err := q.ReabrirParcela(ctx, db.ReabrirParcelaParams{TenantID: quem.TenantID, ID: id})
		if err != nil {
			return fmt.Errorf("reabrir parcela: %w", err)
		}
		if n == 0 {
			return situacaoBarrada(ctx, q, quem.TenantID, id, map[string]string{
				"aberta": "Esta parcela já está em aberto", "cancelada": "Esta parcela foi cancelada",
			})
		}
		return nil
	})
}

func reabrirHTTP(b Transacional) http.HandlerFunc { return parcelaHTTP(b, "reabrir parcela", Reabrir) }
