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

// CriarModelo grava o modelo e os itens em ordem numa transação (cenário 24); o corpo já vem conferido.
// Repetir a chave devolve o modelo que ela já criou, sem regravar os itens.
func CriarModelo(ctx context.Context, b Transacional, tenantID pgtype.UUID, c corpoModelo, chave string) (ModeloBarema, error) {
	if c.Area != "" {
		if err := areaAtiva(ctx, b, tenantID, c.Area); err != nil {
			return ModeloBarema{}, err
		}
	}
	var m ModeloBarema
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		novo, err := q.CriarModeloBarema(ctx, db.CriarModeloBaremaParams{TenantID: tenantID, Nome: c.Nome,
			Area: textoOuNulo(c.Area), TipoDemanda: textoOuNulo(c.TipoDemanda), ChaveIdempotencia: textoOuNulo(chave)})
		if err != nil {
			return fmt.Errorf("criar modelo de barema: %w", err)
		}
		if !novo.Criado {
			ja, err := q.BuscarModeloBarema(ctx, db.BuscarModeloBaremaParams{TenantID: tenantID, ID: novo.ID})
			if err != nil {
				return fmt.Errorf("buscar modelo de barema: %w", err)
			}
			m = ModeloBarema{ID: ja.ID.String(), Nome: ja.Nome, Area: ja.Area.String, TipoDemanda: ja.TipoDemanda.String,
				Base: ja.Base, Itens: ja.Itens}
			return nil
		}
		m = c.modelo(novo.ID, false)
		return trocarItens(ctx, q, tenantID, novo.ID, c.Itens)
	})
	if err != nil {
		return ModeloBarema{}, err
	}
	return m, nil
}

func trocarItens(ctx context.Context, q *db.Queries, tenantID, modeloID pgtype.UUID, itens []string) error {
	err := q.ApagarItensModeloBarema(ctx, db.ApagarItensModeloBaremaParams{TenantID: tenantID, ModeloID: modeloID})
	if err != nil {
		return fmt.Errorf("apagar itens do modelo: %w", err)
	}
	err = q.GravarItensModeloBarema(ctx, db.GravarItensModeloBaremaParams{TenantID: tenantID, ModeloID: modeloID, Rotulos: itens})
	if err != nil {
		return fmt.Errorf("gravar itens do modelo: %w", err)
	}
	return nil
}

func criarModeloHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, chave, ok := lerModelo(w, r)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		m, err := CriarModelo(r.Context(), b, tenant, c, chave)
		if errors.Is(err, ErrAreaInvalida) {
			sessao.Problema(w, http.StatusBadRequest, tituloModeloInvalido)
			return
		}
		if err != nil {
			falhar(w, r, "criar modelo de barema", err)
			return
		}
		responder(w, http.StatusCreated, m)
	}
}
