package contato

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/contato/internal/db"
)

// Banco é o que as consultas precisam: pool ou transação.
type Banco = db.DBTX

// Nomes devolve o nome de cada contato do tenant numa consulta só; id de outro tenant não aparece no mapa.
func Nomes(ctx context.Context, b Banco, tenantID pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	linhas, err := db.New(b).NomesPorIds(ctx, db.NomesPorIdsParams{TenantID: tenantID, Ids: ids})
	if err != nil {
		return nil, fmt.Errorf("nomes de contatos: %w", err)
	}
	nomes := make(map[pgtype.UUID]string, len(linhas))
	for _, l := range linhas {
		nomes[l.ID] = l.Nome
	}
	return nomes, nil
}

// NomesComPalavra devolve os nomes de contato e lead do tenant que têm alguma das palavras (sem acento, em minúscula).
func NomesComPalavra(ctx context.Context, b Banco, tenantID pgtype.UUID, palavras []string) ([]string, error) {
	nomes, err := db.New(b).NomesComPalavra(ctx, db.NomesComPalavraParams{TenantID: tenantID, Palavras: palavras})
	if err != nil {
		return nil, fmt.Errorf("nomes de contatos pela palavra: %w", err)
	}
	return nomes, nil
}
