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

// ListarModelos devolve os modelos do escritório; na primeira vez semeia os 6 iniciais (cenários 25 e 40).
func ListarModelos(ctx context.Context, b Transacional, tenantID pgtype.UUID) ([]ModeloBarema, error) {
	var linhas []db.ListarModelosBaremaRow
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := q.SemearModelosBarema(ctx, tenantID); err != nil {
			return fmt.Errorf("semear modelos de barema: %w", err)
		}
		var err error
		if linhas, err = q.ListarModelosBarema(ctx, tenantID); err != nil {
			return fmt.Errorf("listar modelos de barema: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	modelos := make([]ModeloBarema, len(linhas))
	for i, m := range linhas {
		modelos[i] = ModeloBarema{ID: m.ID.String(), Nome: m.Nome, Area: m.Area.String, TipoDemanda: m.TipoDemanda.String,
			Base: m.Base, Itens: m.Itens}
	}
	return modelos, nil
}

func listarModelosHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tenant, _ := sessao.TenantID(r.Context())
		modelos, err := ListarModelos(r.Context(), b, tenant)
		if err != nil {
			falhar(w, r, "listar modelos de barema", err)
			return
		}
		responder(w, http.StatusOK, map[string]any{"modelos": modelos})
	}
}
