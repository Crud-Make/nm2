package agente

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
)

// CadastroDoAtendimento devolve as instruções publicadas do agente de Atendimento do escritório (spec 029), para outro
// módulo saber o público e a área (spec 036, item 24). Sem agente ou sem versão publicada: texto vazio.
func CadastroDoAtendimento(ctx context.Context, d DBTX, tenant pgtype.UUID) (string, error) {
	p, err := db.New(d).LerPapelParaTurno(ctx, db.LerPapelParaTurnoParams{TenantID: tenant, Papel: PapelAtendimento})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("cadastro do atendimento: %w", err)
	}
	return p.Instrucoes, nil
}
