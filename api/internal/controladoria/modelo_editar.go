package controladoria

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// EditarModelo troca nome, área, tipo e itens; as pastas que já copiaram o modelo não mudam (cenário 26).
// Troca inteira: repetir o mesmo PATCH deixa o mesmo estado.
func EditarModelo(ctx context.Context, b Transacional, tenantID, id pgtype.UUID, c corpoModelo) (ModeloBarema, error) {
	if c.Area != "" {
		if err := areaAtiva(ctx, b, tenantID, c.Area); err != nil {
			return ModeloBarema{}, err
		}
	}
	var base bool
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		var err error
		base, err = q.EditarModeloBarema(ctx, db.EditarModeloBaremaParams{TenantID: tenantID, ID: id, Nome: c.Nome,
			Area: textoOuNulo(c.Area), TipoDemanda: textoOuNulo(c.TipoDemanda)})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrModeloNaoEncontrado
		}
		if err != nil {
			return fmt.Errorf("editar modelo de barema: %w", err)
		}
		return trocarItens(ctx, q, tenantID, id, c.Itens)
	})
	if err != nil {
		return ModeloBarema{}, err
	}
	return c.modelo(id, base), nil
}

func editarModeloHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := idsDoCaminho(r, "id")
		if !ok {
			sessao.Problema(w, http.StatusNotFound, tituloModeloNaoEncontrado)
			return
		}
		c, _, ok := lerModelo(w, r)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		m, err := EditarModelo(r.Context(), b, tenant, ids[0], c)
		switch {
		case errors.Is(err, ErrAreaInvalida):
			sessao.Problema(w, http.StatusBadRequest, tituloModeloInvalido)
		case errors.Is(err, ErrModeloNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, tituloModeloNaoEncontrado)
		case err != nil:
			falhar(w, r, "editar modelo de barema", err)
		default:
			responder(w, http.StatusOK, m)
		}
	}
}
