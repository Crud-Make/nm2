package producao

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/producao/internal/db"
)

// ApagarDocumento apaga o documento do escritório; a tela confirma antes (spec 034, cenário 10).
func ApagarDocumento(ctx context.Context, b Banco, tenantID, id pgtype.UUID) error {
	n, err := db.New(b).ApagarDocumento(ctx, db.ApagarDocumentoParams{TenantID: tenantID, ID: id})
	if err != nil {
		return fmt.Errorf("apagar documento: %w", err)
	}
	if n == 0 {
		return ErrNaoEncontrado
	}
	return nil
}

func apagarDocumentoHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		switch err := ApagarDocumento(r.Context(), b, tenant, id); {
		case errors.Is(err, ErrNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, "Documento não encontrado")
		case err != nil:
			falhar(w, r, "apagar documento", err)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}
}
