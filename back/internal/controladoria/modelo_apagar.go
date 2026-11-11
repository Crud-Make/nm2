package controladoria

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// ApagarModelo apaga o modelo e os itens dele; o barema já copiado para as pastas fica (cenário 26).
// Repetir com a mesma Idempotency-Key responde 404: o estado final é o mesmo.
func ApagarModelo(ctx context.Context, b Banco, tenantID, id pgtype.UUID) error {
	n, err := db.New(b).ApagarModeloBarema(ctx, db.ApagarModeloBaremaParams{TenantID: tenantID, ID: id})
	if err != nil {
		return fmt.Errorf("apagar modelo de barema: %w", err)
	}
	if n == 0 {
		return ErrModeloNaoEncontrado
	}
	return nil
}

func apagarModeloHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := idsDoCaminho(r, "id")
		if !ok {
			sessao.Problema(w, http.StatusNotFound, tituloModeloNaoEncontrado)
			return
		}
		if k := r.Header.Get("Idempotency-Key"); k != "" && (&pgtype.UUID{}).Scan(k) != nil {
			sessao.Problema(w, http.StatusBadRequest, tituloChaveInvalida)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		err := ApagarModelo(r.Context(), b, tenant, ids[0])
		switch {
		case errors.Is(err, ErrModeloNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, tituloModeloNaoEncontrado)
		case err != nil:
			falhar(w, r, "apagar modelo de barema", err)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}
}
