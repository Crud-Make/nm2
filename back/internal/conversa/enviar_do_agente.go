package conversa

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgtype"
)

// ErrNaoEstaComIA vira 409: a conversa já não está com o atendimento automático (spec 018).
var ErrNaoEstaComIA = errors.New("conversa não está com a IA")

// PedidoDoAgente é uma resposta do agente de atendimento ao cliente; Chave é única por turno e envio.
type PedidoDoAgente struct {
	Tenant   pgtype.UUID
	Conversa pgtype.UUID
	Chave    pgtype.UUID
	Texto    string
}

// EnviarDoAgente segue o caminho do Enviar com autor ia e sem usuário: só sai com a conversa na IA, janela aberta
// e cliente sem bloqueio; a mesma chave não envia duas vezes. Recusa da Meta volta como Item em "falhou", sem erro.
func (m *Modulo) EnviarDoAgente(ctx context.Context, p PedidoDoAgente) (Item, error) {
	return m.Enviar(ctx, Pedido{TenantID: p.Tenant, ConversaID: p.Conversa, Chave: p.Chave, Texto: p.Texto, DaIA: true})
}
