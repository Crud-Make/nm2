package controladoria

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// ErrClienteNaoEncontrado vira 404: inexistente, de outro escritório ou já arquivado.
var ErrClienteNaoEncontrado = errors.New("cliente não encontrado")

// Arquivar tira a pasta da carteira e a mantém no banco (spec 031, cenário 12).
func Arquivar(ctx context.Context, b Banco, tenantID, id pgtype.UUID) error {
	n, err := db.New(b).ArquivarCliente(ctx, db.ArquivarClienteParams{TenantID: tenantID, ID: id})
	if err != nil {
		return fmt.Errorf("arquivar cliente: %w", err)
	}
	if n == 0 {
		return ErrClienteNaoEncontrado
	}
	return nil
}

func arquivarHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var id pgtype.UUID
		if id.Scan(r.PathValue("id")) != nil {
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		err := Arquivar(r.Context(), b, tenant, id)
		switch {
		case errors.Is(err, ErrClienteNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
		case err != nil:
			falhar(w, r, "arquivar cliente", err)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}
}
