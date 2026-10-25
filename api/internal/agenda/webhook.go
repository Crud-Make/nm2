package agenda

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agenda/internal/db"
	"github.com/Crud-Make/nm2/api/internal/automacao/gatilho"
	"github.com/Crud-Make/nm2/api/internal/captacao/webhook"
)

// gatilhoDa liga o evento da reunião ao gatilho das automações (spec 018).
var gatilhoDa = map[webhook.Evento]gatilho.Gatilho{
	webhook.ReuniaoMarcada: gatilho.ReuniaoMarcada, webhook.ReuniaoDesmarcada: gatilho.ReuniaoDesmarcada,
}

// emitirReuniao avisa as automações e os webhooks do escritório (spec 017) só com dado público da reunião.
func emitirReuniao(ctx context.Context, tx pgx.Tx, e webhook.Evento, r db.Reunio) error {
	fato := gatilho.Fato{Chave: r.ID.String(), ConversaID: r.ConversaID}
	if err := gatilho.Emitir(ctx, tx, r.TenantID, gatilhoDa[e], fato); err != nil {
		return err
	}
	return webhook.Emitir(ctx, tx, r.TenantID, e, webhook.Fato{Chave: r.ID.String(), Dados: dadosDaReuniao(r)})
}

func dadosDaReuniao(r db.Reunio) map[string]any {
	return map[string]any{
		"reuniaoId": r.ID.String(), "conversaId": r.ConversaID.String(), "inicio": r.Inicio.Time, "fim": r.Fim.Time, "link": r.Link,
	}
}

// RecarregarParaWebhook relê a reunião pelo reuniaoId guardado (reenviar, spec 017 item 15).
func RecarregarParaWebhook(ctx context.Context, pool *pgxpool.Pool, tenantID pgtype.UUID, dados map[string]any) (map[string]any, error) {
	var id pgtype.UUID
	if s, _ := dados["reuniaoId"].(string); id.Scan(s) != nil {
		return nil, webhook.ErrDadoSumiu
	}
	r, err := db.New(pool).BuscarReuniao(ctx, db.BuscarReuniaoParams{TenantID: tenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, webhook.ErrDadoSumiu
	}
	if err != nil {
		return nil, fmt.Errorf("reler reunião: %w", err)
	}
	return dadosDaReuniao(r), nil
}
