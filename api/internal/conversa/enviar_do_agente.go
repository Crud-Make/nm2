package conversa

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
)

// ErrNaoEstaComIA vira 409: a conversa já não está com o atendimento automático (spec 018).
var ErrNaoEstaComIA = errors.New("conversa não está com a IA")

// ErrEquipeNoCelular: alguém da equipe escreveu a este cliente pelo celular do QR code nas últimas 24 h, e a IA cala (spec 068).
var ErrEquipeNoCelular = fmt.Errorf("equipe no celular: %w", ErrNaoEstaComIA)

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

// ChavesEnviadas devolve, das chaves pedidas, as que já viraram mensagem e não falharam: o turno retomado não repete.
func ChavesEnviadas(ctx context.Context, b Banco, tenant pgtype.UUID, chaves []pgtype.UUID) ([]pgtype.UUID, error) {
	enviadas, err := db.New(b).ChavesEnviadas(ctx, db.ChavesEnviadasParams{TenantID: tenant, Chaves: chaves})
	if err != nil {
		return nil, fmt.Errorf("chaves enviadas: %w", err)
	}
	return enviadas, nil
}
