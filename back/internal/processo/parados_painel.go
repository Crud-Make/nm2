package processo

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/processo/internal/db"
)

// Parado é um processo ativo sem movimentação há 30 dias ou mais (spec 049-B, item 11).
type Parado struct {
	ID         pgtype.UUID
	Numero     string
	DiasParado int
}

// ParadosDoPainel devolve o total de parados do tenant e os 20 mais parados; hoje é o dia civil de São Paulo.
func ParadosDoPainel(ctx context.Context, b Banco, tenant pgtype.UUID, hoje time.Time) (int64, []Parado, error) {
	linhas, err := db.New(b).ParadosDoPainel(ctx, db.ParadosDoPainelParams{
		TenantID: tenant, Hoje: pgtype.Date{Time: hoje, Valid: true},
	})
	if err != nil {
		return 0, nil, fmt.Errorf("parados do painel: %w", err)
	}
	out := make([]Parado, len(linhas))
	var total int64
	for i, l := range linhas {
		out[i] = Parado{ID: l.ID, Numero: l.NumeroCnj, DiasParado: int(l.DiasParado)}
		total = l.Total
	}
	return total, out, nil
}
