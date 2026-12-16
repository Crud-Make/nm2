package chat

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// AvisarComoCaco posta o aviso da rodada do Caco (spec 078) na conversa da pessoa com o agente, ligado à ação.
func AvisarComoCaco(ctx context.Context, b Transacional, nomes Nomes, quem sessao.Identidade, texto string, acao pgtype.UUID) error {
	c, _, err := AbrirConversaDoAgente(ctx, b, nomes, quem)
	if err != nil {
		return err
	}
	var conversa pgtype.UUID
	if err := conversa.Scan(c.ID); err != nil {
		return fmt.Errorf("id da conversa do agente: %w", err)
	}
	return eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		m, err := ResponderComoAgente(ctx, tx, quem.TenantID, conversa, texto, pgtype.UUID{})
		if err != nil {
			return err
		}
		var id pgtype.UUID
		if err := id.Scan(m.ID); err != nil {
			return fmt.Errorf("id da mensagem do caco: %w", err)
		}
		if err := db.New(tx).LigarMensagemAoCaco(ctx, db.LigarMensagemAoCacoParams{TenantID: quem.TenantID, ID: id, CacoAcaoID: acao}); err != nil {
			return fmt.Errorf("ligar mensagem ao caco: %w", err)
		}
		return nil
	})
}
