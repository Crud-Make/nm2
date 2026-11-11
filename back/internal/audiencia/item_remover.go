package audiencia

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/audiencia/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// RemoverItem apaga o item do barema (cenário 7); de outro escritório é ErrItemNaoEncontrado.
func RemoverItem(ctx context.Context, b Banco, tenantID, id pgtype.UUID) error {
	_, err := db.New(b).RemoverItemBarema(ctx, db.RemoverItemBaremaParams{TenantID: tenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrItemNaoEncontrado
	}
	if err != nil {
		return fmt.Errorf("remover item do barema: %w", err)
	}
	return nil
}

func removerItemHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r, tituloItemNaoEncontrado)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		err := RemoverItem(r.Context(), b, tenant, id)
		switch {
		case errors.Is(err, ErrItemNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, tituloItemNaoEncontrado)
		case err != nil:
			falhar(w, r, "remover item do barema", err)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}
}
