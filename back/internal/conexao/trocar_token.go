package conexao

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"
)

// ErroSemCanal é o escritório sem WhatsApp ou Instagram cadastrado: não há de quem conferir o token.
var ErroSemCanal = errors.New("escritório sem este canal")

// TrocarToken confere o token na Meta e grava; devolve o cartão atualizado. O token nunca vai para log nem para evento.
// Falhas de meta.ErrTokenRecusado, meta.ErrTokenOutraConta e meta.ErrMetaFora chegam embrulhadas, nada gravado.
func (m *Modulo) TrocarToken(ctx context.Context, tenantID pgtype.UUID, tipo, token string) (Cartao, error) {
	c := m.whatsapp
	if tipo == "instagram" {
		c = m.instagram
	}
	s, err := c.Situacao(ctx, tenantID)
	if err != nil {
		return Cartao{}, err
	}
	if !s.Existe {
		return Cartao{}, ErroSemCanal
	}
	if err := c.TrocarToken(ctx, tenantID, token); err != nil {
		return Cartao{}, fmt.Errorf("trocar token do %s: %w", tipo, err)
	}
	slog.InfoContext(ctx, "conexao.trocada.v1", "canal", tipo, "tenant_id", tenantID.String())
	return m.cartaoMeta(ctx, tenantID, tipo, c)
}
