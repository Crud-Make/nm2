package minutas

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
)

// TentarDeNovo volta a minuta de falhou para gerando e agenda o job; fora de falhou dá ErrEstado.
func (m *Modulo) TentarDeNovo(ctx context.Context, tenant, id pgtype.UUID) (Minuta, error) {
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		mi, err := q.RetomarMinuta(ctx, db.RetomarMinutaParams{TenantID: tenant, ID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrEstado
		}
		if err != nil {
			return fmt.Errorf("retomar minuta: %w", err)
		}
		// Minuta de lote refeita: o lote que já tinha concluído volta a gerando junto com ela.
		if mi.LoteID.Valid {
			if _, err := q.ReabrirLote(ctx, db.ReabrirLoteParams{TenantID: tenant, ID: mi.LoteID}); err != nil {
				return fmt.Errorf("reabrir lote: %w", err)
			}
		}
		return m.agendar(ctx, tx, tenant, id)
	})
	if errors.Is(err, ErrEstado) {
		if _, errAchar := m.achar(ctx, tenant, id); errAchar != nil {
			return Minuta{}, errAchar
		}
	}
	if err != nil {
		return Minuta{}, err
	}
	slog.InfoContext(ctx, EventoPedida, "tenant_id", tenant.String(), "minuta_id", id.String(), "de_novo", true)
	return m.Ver(ctx, tenant, id)
}

func (m *Modulo) tentarDeNovoHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	mi, err := m.TentarDeNovo(r.Context(), identidade(r).TenantID, id)
	if err != nil {
		responderErro(w, r, "tentar minuta de novo", err)
		return
	}
	responder(w, http.StatusAccepted, mi)
}
