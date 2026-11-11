package usuario

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/usuario/internal/db"
)

// Nomes devolve o nome de cada usuário do tenant pelo id; id de outro tenant simplesmente não aparece.
func (m *Modulo) Nomes(ctx context.Context, tenantID pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
	nomes := make(map[pgtype.UUID]string, len(ids))
	if len(ids) == 0 {
		return nomes, nil
	}
	linhas, err := db.New(m.pool).NomesDeUsuarios(ctx, db.NomesDeUsuariosParams{TenantID: tenantID, Ids: ids})
	if err != nil {
		return nil, fmt.Errorf("nomes de usuários: %w", err)
	}
	for _, l := range linhas {
		nomes[l.ID] = l.Nome
	}
	return nomes, nil
}
