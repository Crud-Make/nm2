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
func EditarModelo(ctx context.Context, b Transacional, tenantID, id pgtype.UUID, c corpoModelo) (ModeloBarema, error) {
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		n, err := q.EditarModeloBarema(ctx, db.EditarModeloBaremaParams{TenantID: tenantID, ID: id, Nome: c.Nome,
			Area: textoOuNulo(c.Area), TipoDemanda: textoOuNulo(c.TipoDemanda)})
		if err != nil {
			return fmt.Errorf("editar modelo de barema: %w", err)
		}
		if n == 0 {
			return ErrModeloNaoEncontrado
		}
		return trocarItens(ctx, q, tenantID, id, c.Itens)
	})
	if err != nil {
		return ModeloBarema{}, err
	}
	return ModeloBarema{ID: id.String(), Nome: c.Nome, Area: c.Area, TipoDemanda: c.TipoDemanda, Itens: c.Itens}, nil
}

func editarModeloHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := idsDoCaminho(r, "id")
		if !ok {
			sessao.Problema(w, http.StatusNotFound, tituloModeloNaoEncontrado)
			return
		}
		c, ok := lerModelo(w, r)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		m, err := EditarModelo(r.Context(), b, tenant, ids[0], c)
		switch {
		case errors.Is(err, ErrModeloNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, tituloModeloNaoEncontrado)
		case err != nil:
			falhar(w, r, "editar modelo de barema", err)
		default:
			responder(w, http.StatusOK, m)
		}
	}
}
