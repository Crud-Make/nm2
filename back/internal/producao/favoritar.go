package producao

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/producao/internal/db"
)

// Favoritar marca o modelo só para quem clicou; repetir não duplica (spec 034, cenários 2 e 32).
func Favoritar(ctx context.Context, b Banco, tenantID, usuarioID, modeloID pgtype.UUID) error {
	err := db.New(b).Favoritar(ctx, db.FavoritarParams{TenantID: tenantID, ModeloID: modeloID, UsuarioID: usuarioID})
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code == "23503" {
		return ErrNaoEncontrado // FK composta: modelo inexistente ou de outro escritório
	}
	if err != nil {
		return fmt.Errorf("favoritar: %w", err)
	}
	return nil
}

// Desfavoritar tira o favorito de quem clicou; sem favorito não é erro, modelo fora do escritório é ErrNaoEncontrado.
func Desfavoritar(ctx context.Context, b Banco, tenantID, usuarioID, modeloID pgtype.UUID) error {
	q := db.New(b)
	n, err := q.Desfavoritar(ctx, db.DesfavoritarParams{TenantID: tenantID, ModeloID: modeloID, UsuarioID: usuarioID})
	if err != nil {
		return fmt.Errorf("desfavoritar: %w", err)
	}
	if n > 0 {
		return nil
	}
	_, err = q.BuscarModelo(ctx, db.BuscarModeloParams{TenantID: tenantID, ID: modeloID})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNaoEncontrado
	}
	if err != nil {
		return fmt.Errorf("conferir modelo: %w", err)
	}
	return nil
}

func favoritarHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r)
		if !ok {
			return
		}
		quem := identidade(r)
		err := Favoritar(r.Context(), b, quem.TenantID, quem.UsuarioID, id)
		switch {
		case errors.Is(err, ErrNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, "Modelo não encontrado")
		case err != nil:
			falhar(w, r, "favoritar", err)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}
}

func desfavoritarHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r)
		if !ok {
			return
		}
		quem := identidade(r)
		err := Desfavoritar(r.Context(), b, quem.TenantID, quem.UsuarioID, id)
		switch {
		case errors.Is(err, ErrNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, "Modelo não encontrado")
		case err != nil:
			falhar(w, r, "desfavoritar", err)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}
}
