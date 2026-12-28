package evolution

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/evolution/internal/db"
)

// usoDoCelular guarda só o telefone e a hora da mensagem que alguém do escritório mandou pelo próprio celular, para a IA
// não responder por cima (spec 068, item 2); a do NM 2.0 volta pelo mesmo aviso e não conta.
func (m *Modulo) usoDoCelular(ctx context.Context, tenantID pgtype.UUID, msg mensagemEvo) error {
	fone := telefone(msg.Key.RemoteJid)
	tipo, _ := msg.Message.tipo()
	nossa, err := conversa.SaidaNossa(ctx, m.pool, conversa.Eco{
		Ref: conversa.Ref{TenantID: tenantID, Canal: canal, IDExterno: msg.Key.ID}, Telefone: fone, Tipo: tipo, Texto: msg.Message.texto(),
	})
	if err != nil || nossa {
		return err
	}
	q := db.New(m.pool)
	err = q.RegistrarUsoCelular(ctx, db.RegistrarUsoCelularParams{
		TenantID: tenantID, Telefone: fone, UsadoEm: pgtype.Timestamptz{Time: time.Unix(msg.MessageTimestamp, 0), Valid: true},
	})
	if err != nil {
		return fmt.Errorf("registrar uso do celular: %w", err)
	}
	if err := q.EsquecerUsoCelular(ctx, tenantID); err != nil {
		return fmt.Errorf("esquecer uso antigo do celular: %w", err)
	}
	return nil
}
