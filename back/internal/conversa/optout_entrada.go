package conversa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
)

// MotivoPodePedirParaParar é o motivo da passagem ao humano quando o pedido é só provável.
const MotivoPodePedirParaParar = "Cliente pode ter pedido para parar"

// TratarOptOut roda na transação da mensagem recebida (nova): pedido claro bloqueia o contato, mesmo já
// bloqueado (bloqueou=true); pedido provável só passa a conversa ao humano.
func TratarOptOut(ctx context.Context, tx pgx.Tx, m Mensagem, mensagemID pgtype.UUID, texto string) (bloqueou bool, err error) {
	switch contato.Detectar(texto) {
	case contato.Inequivoco:
		return true, contato.Bloquear(ctx, tx, m.TenantID, m.ContatoID, mensagemID)
	case contato.Provavel:
		// Só a conversa do número que recebeu: a do mesmo cliente em outro número fica como está.
		ids, err := db.New(tx).PassarAoHumanoPelaMensagem(ctx, db.PassarAoHumanoPelaMensagemParams{
			Motivo:   pgtype.Text{String: MotivoPodePedirParaParar, Valid: true},
			TenantID: m.TenantID, MensagemID: mensagemID,
		})
		if err != nil {
			return false, fmt.Errorf("passar ao humano: %w", err)
		}
		return false, abrirAguardando(ctx, tx, m.TenantID, MotivoPodePedirParaParar, ids)
	case contato.NaoPede:
	}
	return false, nil
}
