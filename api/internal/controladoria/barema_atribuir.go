package controladoria

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// AtribuirModelo copia os itens do modelo para a pasta e devolve o barema (cenários 26 e 27): atribuir de novo não
// duplica e modelo sem item não muda nada. Pasta fora do tenant é ErrClienteNaoEncontrado; modelo, ErrModeloNaoEncontrado.
func AtribuirModelo(ctx context.Context, b Banco, tenantID, clienteID, modeloID pgtype.UUID) (Barema, error) {
	q := db.New(b)
	existe, err := q.PastaEModeloExistem(ctx, db.PastaEModeloExistemParams{TenantID: tenantID, ClienteID: clienteID, ModeloID: modeloID})
	switch {
	case err != nil:
		return Barema{}, fmt.Errorf("conferir pasta e modelo: %w", err)
	case !existe.Pasta:
		return Barema{}, ErrClienteNaoEncontrado
	case !existe.Modelo:
		return Barema{}, ErrModeloNaoEncontrado
	}
	if err := q.AtribuirModeloBarema(ctx, db.AtribuirModeloBaremaParams{TenantID: tenantID, ClienteID: clienteID, ModeloID: modeloID}); err != nil {
		return Barema{}, fmt.Errorf("atribuir modelo de barema: %w", err)
	}
	return VerBarema(ctx, b, tenantID, clienteID)
}

type corpoAtribuir struct {
	ModeloID string `json:"modeloId"`
}

func atribuirModeloHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := idsDoCaminho(r, "id")
		if !ok {
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
			return
		}
		var c corpoAtribuir
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err, tituloModeloInvalido)
			return
		}
		var modelo pgtype.UUID
		if modelo.Scan(c.ModeloID) != nil {
			sessao.Problema(w, http.StatusBadRequest, tituloModeloInvalido)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		br, err := AtribuirModelo(r.Context(), b, tenant, ids[0], modelo)
		responderBarema(w, r, br, err)
	}
}
