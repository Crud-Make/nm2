package usuario

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/usuario/internal/db"
)

// Nomes devolve o nome de cada usuário do tenant pelo id; id de outro tenant simplesmente não aparece.
func (m *Modulo) Nomes(ctx context.Context, tenantID pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
	return NomesDeUsuarios(ctx, m.pool, tenantID, ids)
}

// NomesDeUsuarios é o Nomes sem o módulo, para quem só tem o banco (spec 094: nomes nas telas do histórico).
func NomesDeUsuarios(ctx context.Context, b db.DBTX, tenantID pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
	nomes := make(map[pgtype.UUID]string, len(ids))
	if len(ids) == 0 {
		return nomes, nil
	}
	linhas, err := db.New(b).NomesDeUsuarios(ctx, db.NomesDeUsuariosParams{TenantID: tenantID, Ids: ids})
	if err != nil {
		return nil, fmt.Errorf("nomes de usuários: %w", err)
	}
	for _, l := range linhas {
		nomes[l.ID] = l.Nome
	}
	return nomes, nil
}

// NomesDeUsuariosComPalavra devolve os nomes da equipe do tenant que têm alguma das palavras (sem acento, em minúscula).
func NomesDeUsuariosComPalavra(ctx context.Context, b db.DBTX, tenantID pgtype.UUID, palavras []string) ([]string, error) {
	nomes, err := db.New(b).NomesDeUsuariosComPalavra(ctx, db.NomesDeUsuariosComPalavraParams{TenantID: tenantID, Palavras: palavras})
	if err != nil {
		return nil, fmt.Errorf("nomes de usuários pela palavra: %w", err)
	}
	return nomes, nil
}
