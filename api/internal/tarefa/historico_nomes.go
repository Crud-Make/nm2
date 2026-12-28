package tarefa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// NomesDeEspacos devolve o nome de cada espaço do tenant pelo id (spec 094); de outro tenant ou na lixeira não volta.
func NomesDeEspacos(ctx context.Context, b Banco, tenant pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
	nomes := make(map[pgtype.UUID]string, len(ids))
	if len(ids) == 0 {
		return nomes, nil
	}
	linhas, err := db.New(b).NomesDeEspacos(ctx, db.NomesDeEspacosParams{TenantID: tenant, Ids: ids})
	if err != nil {
		return nil, fmt.Errorf("nomes de espaços: %w", err)
	}
	for _, l := range linhas {
		nomes[l.ID] = l.Nome
	}
	return nomes, nil
}
