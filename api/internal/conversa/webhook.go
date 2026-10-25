package conversa

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/automacao/gatilho"
	"github.com/Crud-Make/nm2/api/internal/captacao/webhook"
)

// Dados públicos dos eventos de webhook (spec 017, item 8): sem tenant, usuário, nota interna nem mídia.

func emitirRecebida(ctx context.Context, tx pgx.Tx, m Mensagem, conversaID, mensagemID pgtype.UUID) error {
	fato := gatilho.Fato{Chave: mensagemID.String(), ConversaID: conversaID, MensagemID: mensagemID}
	if err := gatilho.Emitir(ctx, tx, m.TenantID, gatilho.MensagemRecebida, fato); err != nil {
		return err
	}
	return webhook.Emitir(ctx, tx, m.TenantID, webhook.MensagemRecebida, webhook.Fato{Chave: mensagemID.String(), Dados: map[string]any{
		"mensagemId": mensagemID.String(), "conversaId": conversaID.String(), "contatoId": m.ContatoID.String(), "canal": m.Canal,
		"tipo": m.Tipo, "texto": m.Previa, "recebidaEm": m.EnviadaEm,
	}})
}

func emitirEnviada(ctx context.Context, tx pgx.Tx, c Resumo, p Pedido, mensagemID pgtype.UUID) error {
	return webhook.Emitir(ctx, tx, p.TenantID, webhook.MensagemEnviada, webhook.Fato{Chave: mensagemID.String(), Dados: map[string]any{
		"mensagemId": mensagemID.String(), "conversaId": c.ID.String(), "canal": c.Canal,
		"nome": c.ContatoNome, "contato": c.ContatoIDExterno, "texto": p.Texto, "enviadaEm": time.Now().UTC(),
	}})
}

// emitirPassadas: a mesma conversa pode ser passada ao humano várias vezes, então o fato leva o instante.
func emitirPassadas(ctx context.Context, tx pgx.Tx, tenantID pgtype.UUID, motivo string, ids []pgtype.UUID) error {
	agora := time.Now().UTC()
	fatos := make([]webhook.Fato, len(ids))
	for i, id := range ids {
		fatos[i] = webhook.Fato{
			Chave: id.String() + "|" + agora.Format(time.RFC3339Nano),
			Dados: map[string]any{"conversaId": id.String(), "motivo": motivo, "passadaEm": agora},
		}
	}
	return webhook.Emitir(ctx, tx, tenantID, webhook.ConversaPassadaHumano, fatos...)
}

// RecarregarParaWebhook põe nos dados guardados o nome e o contato atuais da conversa (reenviar, spec 017 item 15).
func RecarregarParaWebhook(ctx context.Context, b Banco, tenantID pgtype.UUID, dados map[string]any) (map[string]any, error) {
	var id pgtype.UUID
	if s, _ := dados["conversaId"].(string); id.Scan(s) != nil {
		return nil, webhook.ErrDadoSumiu
	}
	c, err := VerConversa(ctx, b, tenantID, id)
	if errors.Is(err, ErrNaoEncontrada) {
		return nil, webhook.ErrDadoSumiu
	}
	if err != nil {
		return nil, err
	}
	dados["nome"] = c.ContatoNome
	if _, ok := dados["telefone"]; ok && c.Canal == "whatsapp" {
		dados["telefone"] = c.ContatoIDExterno
	}
	if _, ok := dados["contato"]; ok {
		dados["contato"] = c.ContatoIDExterno
	}
	return dados, nil
}
