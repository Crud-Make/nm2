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

// RemoverTestemunha apaga a testemunha e o histórico dela (cenário 18; a confirmação é da tela).
func RemoverTestemunha(ctx context.Context, b Banco, tenantID, id pgtype.UUID) error {
	_, err := db.New(b).RemoverTestemunha(ctx, db.RemoverTestemunhaParams{TenantID: tenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrTestemunhaNaoEncontrada
	}
	if err != nil {
		return fmt.Errorf("remover testemunha: %w", err)
	}
	return nil
}

func removerTestemunhaHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r, tituloTestemunhaNaoEncontrada)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		err := RemoverTestemunha(r.Context(), b, tenant, id)
		switch {
		case errors.Is(err, ErrTestemunhaNaoEncontrada):
			sessao.Problema(w, http.StatusNotFound, tituloTestemunhaNaoEncontrada)
		case err != nil:
			falhar(w, r, "remover testemunha", err)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}
}
