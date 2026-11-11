package contato

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/contato/internal/db"
)

// ContarNovos conta os contatos do tenant criados em [inicio, fim), de todos os canais (spec 039-A, item 3).
func ContarNovos(ctx context.Context, b Banco, tenant pgtype.UUID, inicio, fim time.Time) (int64, error) {
	n, err := db.New(b).ContarContatosNovos(ctx, db.ContarContatosNovosParams{
		TenantID: tenant, Inicio: pgtype.Timestamptz{Time: inicio, Valid: true}, Fim: pgtype.Timestamptz{Time: fim, Valid: true},
	})
	if err != nil {
		return 0, fmt.Errorf("contar contatos novos: %w", err)
	}
	return n, nil
}
