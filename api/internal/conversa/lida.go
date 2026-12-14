package conversa

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
)

// AvisoConversaLida avisa as outras telas do escritório que a conversa foi lida.
const AvisoConversaLida = "conversa.lida.v1"

// ErrNaoEncontrada vira 404 na rota: inclui conversa de outro tenant.
var ErrNaoEncontrada = errors.New("conversa não encontrada")

// MarcarLida zera as não lidas só se nada chegou depois de vistaAte e devolve as não lidas atuais.
// O aviso sai na mesma transação, e só quando zerou: repetir não avisa de novo.
func MarcarLida(ctx context.Context, tx pgx.Tx, tenantID, conversaID pgtype.UUID, vistaAte time.Time) (int32, error) {
	if err := Marcar(ctx, tx, tenantID, conversaID, MarcaNaoLida, false); err != nil {
		return 0, err
	}
	q := db.New(tx)
	r, err := q.MarcarLida(ctx, db.MarcarLidaParams{
		TenantID: tenantID, ID: conversaID, VistaAte: pgtype.Timestamptz{Time: vistaAte, Valid: true},
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNaoEncontrada
	}
	if err != nil {
		return 0, fmt.Errorf("marcar lida: %w", err)
	}
	if !r.Zerou {
		return r.NaoLidas, nil
	}
	err = q.AvisarConversa(ctx, db.AvisarConversaParams{TenantID: tenantID, ConversaID: conversaID, Tipo: AvisoConversaLida})
	if err != nil {
		return 0, fmt.Errorf("avisar %s: %w", AvisoConversaLida, err)
	}
	return 0, nil
}
