package controladoria

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
)

// ClientesTravados devolve os clientes do tenant com o processamento travado (processamento_autorizado = false):
// o histórico deles fica só para o admin (spec 094, cenário 14).
func ClientesTravados(ctx context.Context, b Banco, tenant pgtype.UUID) ([]pgtype.UUID, error) {
	ids, err := db.New(b).ClientesTravados(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("clientes travados: %w", err)
	}
	return ids, nil
}

// ClientesValidos devolve todos os clientes que existem no escritório (excluir é DELETE; arquivado continua válido):
// registro com cliente fora desta lista fica só para o admin (spec 094, Fase 2, item 1).
func ClientesValidos(ctx context.Context, b Banco, tenant pgtype.UUID) ([]pgtype.UUID, error) {
	ids, err := db.New(b).ClientesValidos(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("clientes válidos: %w", err)
	}
	return ids, nil
}
