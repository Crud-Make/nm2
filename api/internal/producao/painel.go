package producao

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/producao/internal/db"
)

// Peticoes é quantas petições finalizadas a pessoa produziu (spec 049-B; PainelJuridico.tsx:198-205).
type Peticoes struct {
	AutorID pgtype.UUID
	Total   int64
}

// PeticoesPorAutor conta as petições finalizadas por autor; autor zero traz as de todos (admin).
func PeticoesPorAutor(ctx context.Context, b Banco, tenant, autor pgtype.UUID) ([]Peticoes, error) {
	linhas, err := db.New(b).PeticoesPorAutor(ctx, db.PeticoesPorAutorParams{TenantID: tenant, AutorID: autor})
	if err != nil {
		return nil, fmt.Errorf("petições por autor: %w", err)
	}
	out := make([]Peticoes, len(linhas))
	for i, l := range linhas {
		out[i] = Peticoes{AutorID: l.AutorID, Total: l.Total}
	}
	return out, nil
}
