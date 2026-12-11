package agente

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/funil"
)

// ErrLeadPerdido recusa agendar ou remarcar retorno de lead perdido (spec 061, item 6); o modelo recebe a recusa.
var ErrLeadPerdido = errors.New("agente: lead perdido, não se agenda retorno")

var canceladoPerdido = motivo{"lead_perdido", "lead perdido"}

// CancelarRetornosDoContato roda na transação da perda (spec 061, itens 6 e 15): cancela o vivo de toda conversa do
// contato, com um evento por retorno; reabrir não revive nenhum.
func CancelarRetornosDoContato(ctx context.Context, tx pgx.Tx, tenant, contato, usuario pgtype.UUID) error {
	cancelados, err := db.New(tx).CancelarRetornosDoContato(ctx, db.CancelarRetornosDoContatoParams{
		Motivo: canceladoPerdido.texto, CanceladoPorUsuario: usuario, TenantID: tenant, ContatoID: contato,
	})
	if err != nil {
		return fmt.Errorf("cancelar retornos do contato: %w", err)
	}
	for _, c := range cancelados {
		if err := publicarRetornoCancelado(ctx, tx, tenant, c.ConversaID, c.ID); err != nil {
			return err
		}
		logCancelado(ctx, tenant, c.ConversaID, c.ID, canceladoPerdido, usuario)
	}
	return nil
}

// perdaDa lê a perda do contato da conversa; ok=false quando o lead não está perdido.
func perdaDa(ctx context.Context, b DBTX, tenant, conv pgtype.UUID) (db.PerdaDaConversaRow, bool, error) {
	p, err := db.New(b).PerdaDaConversa(ctx, db.PerdaDaConversaParams{TenantID: tenant, ConversaID: conv})
	if errors.Is(err, pgx.ErrNoRows) {
		return p, false, nil
	}
	if err != nil {
		return p, false, fmt.Errorf("ler perda do lead: %w", err)
	}
	return p, true, nil
}

// naoPerdido barra o retorno de lead perdido.
func naoPerdido(ctx context.Context, b DBTX, tenant, conv pgtype.UUID) error {
	_, perdido, err := perdaDa(ctx, b, tenant, conv)
	if err == nil && perdido {
		return ErrLeadPerdido
	}
	return err
}

// blocoDaPerda põe no contexto do turno "lead perdido em <data>: <motivo>" (spec 061, Agente integrado).
func blocoDaPerda(p db.PerdaDaConversaRow) string {
	rotulo, ok := funil.MotivosPerda[p.MotivoPerda]
	if !ok {
		rotulo = p.MotivoPerda
	}
	return fmt.Sprintf("\n## Lead perdido em %s: %s\nAtenda se o cliente escrever, mas não cobre nem agende retorno.\n",
		p.PerdidoEm.Time.In(fusoDoMes).Format("02/01/2006"), rotulo)
}
