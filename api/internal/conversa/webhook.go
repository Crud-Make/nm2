package conversa

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/automacao/gatilho"
	"github.com/Crud-Make/nm2/api/internal/captacao/webhook"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
)

// Eventos que a conversa publica no barramento (spec 043).
var (
	EventoMensagemRecebida = eventos.Declarar("mensagem.recebida.v1")
	EventoMensagemEnviada  = eventos.Declarar(AvisoMensagemEnviada)
	EventoConversaPassada  = eventos.Declarar(AvisoConversaPassada)
)

// Automações e webhook de saída assinam na transação, aqui e não no main, porque os testes das specs 017 e 018
// rodam sem o main e têm de continuar iguais (spec 043, cenários 3 e 5).
func init() {
	eventos.AssinarNaTransacao(EventoMensagemRecebida, "automacao", gatilho.Assinante(gatilho.MensagemRecebida))
	eventos.AssinarNaTransacao(EventoMensagemRecebida, "webhook", webhook.Assinante(webhook.MensagemRecebida))
	eventos.AssinarNaTransacao(EventoMensagemEnviada, "webhook", webhook.Assinante(webhook.MensagemEnviada))
	eventos.AssinarNaTransacao(EventoConversaPassada, "webhook", webhook.Assinante(webhook.ConversaPassadaHumano))
}

// O Extra é o corpo público do webhook (spec 017, item 8): sem tenant, usuário, nota interna nem mídia.

func emitirRecebida(ctx context.Context, tx pgx.Tx, m Mensagem, conversaID, mensagemID pgtype.UUID) error {
	dados := eventos.Dados{"mensagemId": mensagemID.String(), "conversaId": conversaID.String(), "canal": m.Canal}
	return eventos.Publicar(ctx, tx, m.TenantID, eventos.Evento{Nome: EventoMensagemRecebida, Chave: mensagemID.String(), Dados: dados.ComID("contatoId", m.ContatoID), Extra: map[string]any{
		"mensagemId": mensagemID.String(), "conversaId": conversaID.String(), "contatoId": m.ContatoID.String(), "canal": m.Canal,
		"tipo": m.Tipo, "texto": m.Previa, "recebidaEm": m.EnviadaEm,
	}})
}

func emitirEnviada(ctx context.Context, tx pgx.Tx, c Resumo, p Pedido, mensagemID pgtype.UUID) error {
	dados := eventos.Dados{"mensagemId": mensagemID.String(), "conversaId": c.ID.String(), "canal": c.Canal}
	return eventos.Publicar(ctx, tx, p.TenantID, eventos.Evento{Nome: EventoMensagemEnviada, Chave: mensagemID.String(), Dados: dados, Extra: map[string]any{
		"mensagemId": mensagemID.String(), "conversaId": c.ID.String(), "canal": c.Canal,
		"nome": c.ContatoNome, "contato": c.ContatoIDExterno, "texto": p.Texto, "enviadaEm": time.Now().UTC(),
	}})
}

// emitirPassadas: a mesma conversa pode ser passada ao humano várias vezes, então a chave leva o instante.
func emitirPassadas(ctx context.Context, tx pgx.Tx, tenantID pgtype.UUID, motivo string, ids []pgtype.UUID) error {
	agora := time.Now().UTC()
	for _, id := range ids {
		err := eventos.Publicar(ctx, tx, tenantID, eventos.Evento{
			Nome: EventoConversaPassada, Chave: id.String() + "|" + agora.Format(time.RFC3339Nano), Dados: eventos.Dados{"conversaId": id.String()},
			Extra: map[string]any{"conversaId": id.String(), "motivo": motivo, "passadaEm": agora},
		})
		if err != nil {
			return err
		}
	}
	return nil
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
