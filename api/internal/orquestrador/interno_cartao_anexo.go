package orquestrador

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// CartaoDoAnexo grava, na transação da mensagem do anexo, o pedido já fechado como proposta e o cartão da ação que o
// portão segurou acima do teto (spec 092): o aceite segue o mesmo caminho do cartão do chat.
func CartaoDoAnexo(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, conversa, mensagem pgtype.UUID, a equipe.Acao, dominio string) (pgtype.UUID, error) {
	q := db.New(tx)
	p, err := q.CriarPedidoInterno(ctx, db.CriarPedidoInternoParams{TenantID: quem.TenantID, UsuarioID: quem.UsuarioID,
		ConversaID: conversa, MensagemID: mensagem})
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("pedido do cartão do anexo: %w", err)
	}
	if _, err := q.FecharPedidoInterno(ctx, db.FecharPedidoInternoParams{TenantID: quem.TenantID, ID: p.ID,
		Dominio: pgtype.Text{String: dominio, Valid: true}, Resultado: resultadoPropos, Ferramentas: []string{}}); err != nil {
		return pgtype.UUID{}, fmt.Errorf("fechar pedido do cartão do anexo: %w", err)
	}
	return criarProposta(ctx, tx, propostaDeAcao(db.CriarPropostaInternaParams{TenantID: quem.TenantID, PedidoID: p.ID,
		UsuarioID: quem.UsuarioID, ConversaID: conversa}, a))
}
