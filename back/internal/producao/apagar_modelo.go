package producao

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/producao/internal/db"
)

// ApagarModelo apaga só se quem pede é o autor ou admin; os documentos gerados ficam (spec 034, cenários 3 e 10).
func ApagarModelo(ctx context.Context, b Banco, tenantID, usuarioID, id pgtype.UUID) error {
	q := db.New(b)
	n, err := q.ApagarModelo(ctx, db.ApagarModeloParams{TenantID: tenantID, ID: id, UsuarioID: usuarioID})
	if err != nil {
		return fmt.Errorf("apagar modelo: %w", err)
	}
	if n > 0 {
		return nil
	}
	_, err = q.BuscarModelo(ctx, db.BuscarModeloParams{TenantID: tenantID, ID: id})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return ErrNaoEncontrado
	case err != nil:
		return fmt.Errorf("conferir modelo: %w", err)
	}
	return ErrSoAutorOuAdmin
}

func apagarModeloHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r)
		if !ok {
			return
		}
		quem := identidade(r)
		err := ApagarModelo(r.Context(), b, quem.TenantID, quem.UsuarioID, id)
		switch {
		case errors.Is(err, ErrNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, "Modelo não encontrado")
		case errors.Is(err, ErrSoAutorOuAdmin):
			sessao.Problema(w, http.StatusForbidden, "Só o autor ou um admin apaga o modelo")
		case err != nil:
			falhar(w, r, "apagar modelo", err)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}
}
