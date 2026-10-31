package captacao

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/automacao/gatilho"
	"github.com/Crud-Make/nm2/api/internal/captacao/webhook"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
)

// EventoLeadRecebido é o lead novo no barramento (spec 043).
var EventoLeadRecebido = eventos.Declarar("lead.recebido.v1")

// Automações e webhook de saída assinam na transação, aqui e não no main, porque os testes das specs 017 e 018
// rodam sem o main e têm de continuar iguais (spec 043, cenários 3 e 5).
func init() {
	eventos.AssinarNaTransacao(EventoLeadRecebido, "automacao", gatilho.Assinante(gatilho.LeadRecebido))
	eventos.AssinarNaTransacao(EventoLeadRecebido, "webhook", webhook.Assinante(webhook.LeadRecebido))
}

// emitirLead publica o lead novo; o Extra leva aos webhooks (spec 017) só o que o formulário trouxe, sem consentimento nem extras.
func emitirLead(ctx context.Context, tx pgx.Tx, r recebido, chegadaID, contatoID, conversaID pgtype.UUID) error {
	dados := eventos.Dados{"chegadaId": chegadaID.String(), "fonteId": r.fonte.ID.String()}.ComID("conversaId", conversaID).ComID("contatoId", contatoID)
	return eventos.Publicar(ctx, tx, r.fonte.TenantID, eventos.Evento{Nome: EventoLeadRecebido, Chave: chegadaID.String(), Dados: dados, Extra: map[string]any{
		"nome": r.lead.Nome, "telefone": r.fone, "email": r.lead.Email, "mensagem": r.lead.Mensagem,
		"origem": r.fonte.Nome, "contatoId": contatoID.String(), "conversaId": conversaID.String(), "recebidoEm": time.Now().UTC(),
	}})
}
