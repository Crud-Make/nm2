package minutas

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// Descartar põe a minuta em descartada; de outro tenant ou sigilosa alheia dá ErrNaoEncontrada.
func (m *Modulo) Descartar(ctx context.Context, q Quem, id pgtype.UUID) (Minuta, error) {
	tenant := q.TenantID
	l, err := m.acharPara(ctx, q, id)
	if err != nil {
		return Minuta{}, err
	}
	var n int64
	err = pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		linhas, errTx := db.New(tx).DescartarMinuta(ctx, db.DescartarMinutaParams{TenantID: tenant, ID: id})
		if errTx != nil {
			return fmt.Errorf("descartar minuta: %w", errTx)
		}
		if n = linhas; n == 0 {
			return nil
		}
		return publicar(ctx, tx, tenant, EventoDescartada, id.String(), daMinuta(id, l.ContatoID))
	})
	if err != nil {
		return Minuta{}, err
	}
	mi, err := m.Ver(ctx, q, id)
	if err != nil {
		return Minuta{}, err
	}
	if n > 0 {
		slog.InfoContext(ctx, string(EventoDescartada), "tenant_id", tenant.String(), "minuta_id", id.String(), "versao_atual", mi.VersaoAtual)
	}
	return mi, nil
}

func (m *Modulo) descartarHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	mi, err := m.Descartar(r.Context(), quemDe(r), id)
	if err != nil {
		responderErro(w, r, "descartar minuta", err)
		return
	}
	responder(w, http.StatusOK, mi)
}
