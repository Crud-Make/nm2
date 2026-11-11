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

// DesligarContato tira a ligação; o contato e as conversas ficam. Sem ligação é ErrClienteNaoEncontrado (cenário 19).
func DesligarContato(ctx context.Context, b Banco, tenantID, clienteID, contatoID pgtype.UUID) error {
	n, err := db.New(b).DesligarContato(ctx, db.DesligarContatoParams{TenantID: tenantID, ClienteID: clienteID, ContatoID: contatoID})
	if err != nil {
		return fmt.Errorf("desligar contato: %w", err)
	}
	if n == 0 {
		return ErrClienteNaoEncontrado
	}
	return nil
}

func desligarContatoHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := idsDoCaminho(r, "id", "contatoId")
		if !ok {
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		err := DesligarContato(r.Context(), b, tenant, ids[0], ids[1])
		switch {
		case errors.Is(err, ErrClienteNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
		case err != nil:
			falhar(w, r, "desligar contato", err)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}
}
