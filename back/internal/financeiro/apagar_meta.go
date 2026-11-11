package financeiro

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// ApagarMeta apaga a meta do escritório com as tarefas (CASCADE); a de outro escritório é inexistente.
func ApagarMeta(ctx context.Context, b Banco, tenant, id pgtype.UUID) error {
	n, err := db.New(b).ApagarMeta(ctx, db.ApagarMetaParams{TenantID: tenant, ID: id})
	if err != nil {
		return fmt.Errorf("apagar meta: %w", err)
	}
	if n == 0 {
		return ErrMetaNaoEncontrada
	}
	return nil
}

func apagarMetaHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r, "Meta não encontrada")
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		if err := ApagarMeta(r.Context(), b, tenant, id); err != nil {
			falhar(w, r, "apagar meta", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
