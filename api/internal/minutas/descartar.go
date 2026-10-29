package minutas

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
)

// EventoDescartada sai uma vez por minuta; descartar de novo devolve o mesmo resultado sem evento.
const EventoDescartada = "minuta.descartada.v1"

// Descartar põe a minuta em descartada; de outro tenant ou sigilosa alheia dá ErrNaoEncontrada.
func (m *Modulo) Descartar(ctx context.Context, q Quem, id pgtype.UUID) (Minuta, error) {
	tenant := q.TenantID
	if _, err := m.acharPara(ctx, q, id); err != nil {
		return Minuta{}, err
	}
	n, err := db.New(m.pool).DescartarMinuta(ctx, db.DescartarMinutaParams{TenantID: tenant, ID: id})
	if err != nil {
		return Minuta{}, fmt.Errorf("descartar minuta: %w", err)
	}
	mi, err := m.Ver(ctx, q, id)
	if err != nil {
		return Minuta{}, err
	}
	if n > 0 {
		slog.InfoContext(ctx, EventoDescartada, "tenant_id", tenant.String(), "minuta_id", id.String(), "versao_atual", mi.VersaoAtual)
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
