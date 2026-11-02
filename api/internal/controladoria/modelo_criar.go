package controladoria

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// CriarModelo grava o modelo e os itens em ordem numa transação (cenário 24); o corpo já vem conferido.
func CriarModelo(ctx context.Context, b Transacional, tenantID pgtype.UUID, c corpoModelo) (ModeloBarema, error) {
	var id pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		var err error
		id, err = q.CriarModeloBarema(ctx, db.CriarModeloBaremaParams{TenantID: tenantID, Nome: c.Nome,
			Area: textoOuNulo(c.Area), TipoDemanda: textoOuNulo(c.TipoDemanda)})
		if err != nil {
			return fmt.Errorf("criar modelo de barema: %w", err)
		}
		return trocarItens(ctx, q, tenantID, id, c.Itens)
	})
	if err != nil {
		return ModeloBarema{}, err
	}
	return ModeloBarema{ID: id.String(), Nome: c.Nome, Area: c.Area, TipoDemanda: c.TipoDemanda, Itens: c.Itens}, nil
}

func trocarItens(ctx context.Context, q *db.Queries, tenantID, modeloID pgtype.UUID, itens []string) error {
	err := q.TrocarItensModeloBarema(ctx, db.TrocarItensModeloBaremaParams{TenantID: tenantID, ModeloID: modeloID, Rotulos: itens})
	if err != nil {
		return fmt.Errorf("gravar itens do modelo: %w", err)
	}
	return nil
}

// lerModelo lê e confere o corpo; false já respondeu 400, 413 ou 422.
func lerModelo(w http.ResponseWriter, r *http.Request) (corpoModelo, bool) {
	var c corpoModelo
	if err := lerCorpo(r, &c); err != nil {
		recusarCorpo(w, err, tituloModeloInvalido)
		return c, false
	}
	if !c.conferir() {
		sessao.Problema(w, http.StatusUnprocessableEntity, tituloModeloInvalido)
		return c, false
	}
	return c, true
}

func criarModeloHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, ok := lerModelo(w, r)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		m, err := CriarModelo(r.Context(), b, tenant, c)
		if err != nil {
			falhar(w, r, "criar modelo de barema", err)
			return
		}
		responder(w, http.StatusCreated, m)
	}
}
