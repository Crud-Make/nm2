package conhecimento

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/agente"
	"github.com/Crud-Make/nm2/back/internal/conhecimento/internal/db"
)

// AcertoDasConsultas conta as consultas gravadas desde a data (o ensaio não grava) e quantas tiveram a melhor nota no
// Limiar, o mesmo da busca (spec 052, cenário 2); agente nulo = todas do escritório.
func AcertoDasConsultas(pool *pgxpool.Pool) agente.AcertoDoMaterial {
	return func(ctx context.Context, tenant, agenteID pgtype.UUID, desde time.Time) (int64, int64, error) {
		l, err := db.New(pool).AcertoDasConsultas(ctx, db.AcertoDasConsultasParams{TenantID: tenant, AgenteID: agenteID,
			Desde: pgtype.Timestamptz{Time: desde, Valid: true}, Limiar: Limiar})
		if err != nil {
			return 0, 0, fmt.Errorf("acerto das consultas: %w", err)
		}
		return l.Total, l.Boas, nil
	}
}
