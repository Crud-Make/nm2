package controladoria

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ErrClienteComRecebimentos vira 409: recebimentos seguram a pasta (FK restrict).
var ErrClienteComRecebimentos = errors.New("cliente tem recebimentos")

// Apagar tira a pasta do banco de vez, com documentos, barema, audiências, propostas e ações do Caco (pedido do Thiago, 16/12/2026).
func Apagar(ctx context.Context, b Transacional, tenantID, id pgtype.UUID) error {
	return eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		receb, err := q.TravarClienteParaApagar(ctx, db.TravarClienteParaApagarParams{TenantID: tenantID, ID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrClienteNaoEncontrado
		}
		if err != nil {
			return fmt.Errorf("travar cliente: %w", err)
		}
		if receb > 0 {
			return ErrClienteComRecebimentos
		}
		if err := q.ApagarAcoesCacoDoCliente(ctx, db.ApagarAcoesCacoDoClienteParams{TenantID: tenantID, ID: id}); err != nil {
			return fmt.Errorf("apagar ações do caco: %w", err)
		}
		if err := q.ApagarDependentesDoCliente(ctx, db.ApagarDependentesDoClienteParams{Column1: tenantID, Column2: id}); err != nil {
			return fmt.Errorf("apagar dependentes: %w", err)
		}
		if err := q.ApagarCliente(ctx, db.ApagarClienteParams{TenantID: tenantID, ID: id}); err != nil {
			return fmt.Errorf("apagar cliente: %w", err)
		}
		return nil
	})
}

func apagarHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var id pgtype.UUID
		if id.Scan(r.PathValue("id")) != nil {
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		err := Apagar(r.Context(), b, tenant, id)
		switch {
		case errors.Is(err, ErrClienteNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
		case errors.Is(err, ErrClienteComRecebimentos):
			sessao.Problema(w, http.StatusConflict, "tem recebimentos")
		case err != nil:
			falhar(w, r, "apagar cliente", err)
		default:
			slog.InfoContext(r.Context(), "controladoria: pasta apagada", "cliente_id", id.String())
			w.WriteHeader(http.StatusNoContent)
		}
	}
}
