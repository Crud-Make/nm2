package captacao

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/automacao/gatilho"
	"github.com/Crud-Make/nm2/api/internal/captacao/webhook"
)

// emitirLead avisa os webhooks do lead novo (spec 017) só com o que o formulário trouxe; sem consentimento nem extras.
func emitirLead(ctx context.Context, tx pgx.Tx, r recebido, chegadaID, contatoID, conversaID pgtype.UUID) error {
	fato := gatilho.Fato{Chave: chegadaID.String(), ConversaID: conversaID, FonteID: r.fonte.ID}
	if err := gatilho.Emitir(ctx, tx, r.fonte.TenantID, gatilho.LeadRecebido, fato); err != nil {
		return err
	}
	return webhook.Emitir(ctx, tx, r.fonte.TenantID, webhook.LeadRecebido, webhook.Fato{Chave: chegadaID.String(), Dados: map[string]any{
		"nome": r.lead.Nome, "telefone": r.fone, "email": r.lead.Email, "mensagem": r.lead.Mensagem,
		"origem": r.fonte.Nome, "contatoId": contatoID.String(), "conversaId": conversaID.String(), "recebidoEm": time.Now().UTC(),
	}})
}
