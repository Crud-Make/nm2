package conversa

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/captacao/webhook"
)

// Dados públicos dos eventos de webhook (spec 017, item 8): sem tenant, usuário, nota interna nem mídia.

func emitirRecebida(ctx context.Context, tx pgx.Tx, m Mensagem, mensagemID pgtype.UUID) error {
	return webhook.Emitir(ctx, tx, m.TenantID, webhook.MensagemRecebida, mensagemID.String(), map[string]any{
		"mensagemId": mensagemID.String(), "contatoId": m.ContatoID.String(), "canal": m.Canal,
		"tipo": m.Tipo, "texto": m.Previa, "recebidaEm": m.EnviadaEm,
	})
}

func emitirEnviada(ctx context.Context, tx pgx.Tx, c Resumo, p Pedido, mensagemID pgtype.UUID) error {
	return webhook.Emitir(ctx, tx, p.TenantID, webhook.MensagemEnviada, mensagemID.String(), map[string]any{
		"mensagemId": mensagemID.String(), "conversaId": c.ID.String(), "canal": c.Canal,
		"nome": c.ContatoNome, "contato": c.ContatoIDExterno, "texto": p.Texto, "enviadaEm": time.Now().UTC(),
	})
}

// emitirPassadas: a mesma conversa pode ser passada ao humano várias vezes, então o fato leva o instante.
func emitirPassadas(ctx context.Context, tx pgx.Tx, tenantID pgtype.UUID, motivo string, ids []pgtype.UUID) error {
	agora := time.Now().UTC()
	for _, id := range ids {
		err := webhook.Emitir(ctx, tx, tenantID, webhook.ConversaPassadaHumano, id.String()+"|"+agora.Format(time.RFC3339Nano),
			map[string]any{"conversaId": id.String(), "motivo": motivo, "passadaEm": agora})
		if err != nil {
			return err
		}
	}
	return nil
}
