package minutas

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// TentarDeNovo volta a minuta de falhou para gerando e agenda o job; fora de falhou dá ErrEstado, sigilosa alheia ErrNaoEncontrada.
func (m *Modulo) TentarDeNovo(ctx context.Context, quem Quem, id pgtype.UUID) (Minuta, error) {
	tenant := quem.TenantID
	if _, err := m.acharDocumento(ctx, quem, id); err != nil {
		return Minuta{}, err
	}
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
	if err != nil {
		return Minuta{}, err
	}
	slog.InfoContext(ctx, string(EventoPedida), "tenant_id", tenant.String(), "minuta_id", id.String(), "de_novo", true)
	return m.Ver(ctx, quem, id)
}

func (m *Modulo) tentarDeNovoHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	mi, err := m.TentarDeNovo(r.Context(), quemDe(r), id)
	if err != nil {
		responderErro(w, r, "tentar minuta de novo", err)
		return
	}
	responder(w, http.StatusAccepted, mi)
}
