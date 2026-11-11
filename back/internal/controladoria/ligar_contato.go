package controladoria

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

const tituloContatoEmOutraPasta = "Este contato já está ligado a outra pasta"

// ErrContatoEmOutraPasta vira 409: o contato fica em no máximo uma pasta (spec 031, cenário 19).
var ErrContatoEmOutraPasta = errors.New("contato em outra pasta")

// LigarContato liga o contato à pasta; repetir não duplica. Pasta ou contato fora do tenant é ErrClienteNaoEncontrado.
func LigarContato(ctx context.Context, b Banco, tenantID, clienteID, contatoID pgtype.UUID) error {
	achados, err := db.New(b).LigarContato(ctx, db.LigarContatoParams{TenantID: tenantID, ClienteID: clienteID, ContatoID: contatoID})
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code == "23505" {
		return ErrContatoEmOutraPasta // UNIQUE (tenant_id, contato_id)
	}
	if err != nil {
		return fmt.Errorf("ligar contato: %w", err)
	}
	if achados == 0 {
		return ErrClienteNaoEncontrado
	}
	return nil
}

func ligarContatoHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := idsDoCaminho(r, "id", "contatoId")
		if !ok {
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		err := LigarContato(r.Context(), b, tenant, ids[0], ids[1])
		switch {
		case errors.Is(err, ErrClienteNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
		case errors.Is(err, ErrContatoEmOutraPasta):
			sessao.Problema(w, http.StatusConflict, tituloContatoEmOutraPasta)
		case err != nil:
			falhar(w, r, "ligar contato", err)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}
}
