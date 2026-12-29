package controladoria

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
)

// NomesDeClientes devolve o nome de cada cliente do tenant pelo id (spec 094); de outro tenant ou excluído não volta.
func NomesDeClientes(ctx context.Context, b Banco, tenant pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
	nomes := make(map[pgtype.UUID]string, len(ids))
	if len(ids) == 0 {
		return nomes, nil
	}
	linhas, err := db.New(b).NomesDeClientes(ctx, db.NomesDeClientesParams{TenantID: tenant, Ids: ids})
	if err != nil {
		return nil, fmt.Errorf("nomes de clientes: %w", err)
	}
	for _, l := range linhas {
		nomes[l.ID] = l.Nome
	}
	return nomes, nil
}

// NomesDeClientesComPalavra devolve os nomes de cliente do tenant que têm alguma das palavras (sem acento, em minúscula).
func NomesDeClientesComPalavra(ctx context.Context, b Banco, tenant pgtype.UUID, palavras []string) ([]string, error) {
	nomes, err := db.New(b).NomesDeClientesComPalavra(ctx, db.NomesDeClientesComPalavraParams{TenantID: tenant, Palavras: palavras})
	if err != nil {
		return nil, fmt.Errorf("nomes de clientes pela palavra: %w", err)
	}
	return nomes, nil
}
