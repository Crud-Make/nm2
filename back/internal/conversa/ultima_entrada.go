package conversa

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
)

// UltimaEntrada é quando chegou a última mensagem do cliente pelo canal; tempo zero se nunca chegou.
func (m *Modulo) UltimaEntrada(ctx context.Context, tenantID pgtype.UUID, canal string) (time.Time, error) {
	em, err := db.New(m.pool).UltimaEntrada(ctx, db.UltimaEntradaParams{TenantID: tenantID, Canal: canal})
	if err != nil {
		return time.Time{}, fmt.Errorf("última mensagem de entrada: %w", err)
	}
	return em.Time, nil
}
