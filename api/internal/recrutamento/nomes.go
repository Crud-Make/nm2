package recrutamento

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/recrutamento/internal/db"
)

// NomesDeCandidatosComPalavra devolve os candidatos do tenant que têm alguma das palavras (sem acento, em minúscula).
func NomesDeCandidatosComPalavra(ctx context.Context, b db.DBTX, tenant pgtype.UUID, palavras []string) ([]string, error) {
	nomes, err := db.New(b).NomesDeCandidatosComPalavra(ctx, db.NomesDeCandidatosComPalavraParams{TenantID: tenant, Palavras: palavras})
	if err != nil {
		return nil, fmt.Errorf("nomes de candidatos pela palavra: %w", err)
	}
	return nomes, nil
}
