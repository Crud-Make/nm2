package webhook

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/captacao/internal/db"
)

// CriarDestino confere a URL (anti-SSRF), gera o segredo e devolve o texto dele, que só aparece aqui.
func (m *Modulo) CriarDestino(ctx context.Context, tenantID pgtype.UUID, d Dados) (Destino, string, error) {
	if err := validarURL(ctx, m.resolver, *d.URL); err != nil {
		return Destino{}, "", err
	}
	segredo, cifrado, err := m.cifrarSegredo(tenantID)
	if err != nil {
		return Destino{}, "", err
	}
	l, err := db.New(m.pool).CriarDestinoWebhook(ctx, db.CriarDestinoWebhookParams{
		TenantID: tenantID, Nome: *d.Nome, Url: *d.URL, Eventos: d.Eventos, SegredoCifrado: cifrado,
	})
	if err != nil {
		return Destino{}, "", fmt.Errorf("criar destino: %w", err)
	}
	slog.InfoContext(ctx, "webhook_saida.destino_criado", "tenant_id", tenantID.String(), "destino_id", l.ID.String())
	destino := destinoDe(db.ListarDestinosWebhookRow(l))
	if d.Ativo != nil && !*d.Ativo {
		destino, err = m.AlterarDestino(ctx, tenantID, l.ID, Dados{Ativo: d.Ativo})
	}
	return destino, segredo, err
}
