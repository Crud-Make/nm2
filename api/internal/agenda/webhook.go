package agenda

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/api/internal/agenda/internal/db"
	"github.com/Crud-Make/nm2/api/internal/captacao/webhook"
)

// emitirReuniao avisa os webhooks do escritório (spec 017) só com dado público da reunião.
func emitirReuniao(ctx context.Context, tx pgx.Tx, e webhook.Evento, r db.Reunio) error {
	return webhook.Emitir(ctx, tx, r.TenantID, e, r.ID.String(), map[string]any{
		"reuniaoId": r.ID.String(), "conversaId": r.ConversaID.String(), "inicio": r.Inicio.Time, "fim": r.Fim.Time, "link": r.Link,
	})
}
