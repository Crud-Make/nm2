package conversa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
)

// MotivoPodePedirParaParar é o motivo da passagem ao humano quando o pedido é só provável.
const MotivoPodePedirParaParar = "Cliente pode ter pedido para parar"

// TratarOptOut roda na transação da mensagem recebida (nova): pedido claro bloqueia o contato, mesmo já
// bloqueado; pedido provável só passa a conversa ao humano.
func TratarOptOut(ctx context.Context, tx pgx.Tx, m Mensagem, mensagemID pgtype.UUID, texto string) error {
	switch contato.Detectar(texto) {
	case contato.Inequivoco:
		return contato.Bloquear(ctx, tx, m.TenantID, m.ContatoID, mensagemID)
	case contato.Provavel:
		ids, err := db.New(tx).PassarAoHumano(ctx, db.PassarAoHumanoParams{
			Motivo:   pgtype.Text{String: MotivoPodePedirParaParar, Valid: true},
			TenantID: m.TenantID, ContatoID: m.ContatoID, Canal: m.Canal,
		})
		if err != nil {
			return fmt.Errorf("passar ao humano: %w", err)
		}
		return abrirAguardando(ctx, tx, m.TenantID, ids)
	case contato.NaoPede:
	}
	return nil
}
