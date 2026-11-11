package controladoria

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// ListarModelos devolve os modelos do escritório, base primeiro; só lê (os 6 iniciais nascem com o tenant, cenários 25 e 40).
func ListarModelos(ctx context.Context, b Banco, tenantID pgtype.UUID) ([]ModeloBarema, error) {
	linhas, err := db.New(b).ListarModelosBarema(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("listar modelos de barema: %w", err)
	}
	modelos := make([]ModeloBarema, len(linhas))
	for i, m := range linhas {
		modelos[i] = ModeloBarema{ID: m.ID.String(), Nome: m.Nome, Area: m.Area.String, TipoDemanda: m.TipoDemanda.String,
			Base: m.Base, Itens: m.Itens}
	}
	return modelos, nil
}

func listarModelosHTTP(b Banco) http.HandlerFunc {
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
