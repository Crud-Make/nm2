package orquestrador

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/orquestrador/internal/db"
)

// Listar devolve até 50 propostas do status, mais novas primeiro; conversa inválida não filtra.
func (m *Modulo) Listar(ctx context.Context, tenant pgtype.UUID, status string, conversaID pgtype.UUID) ([]Proposta, error) {
	linhas, err := db.New(m.pool).ListarPropostas(ctx, db.ListarPropostasParams{TenantID: tenant, Status: status, ConversaID: conversaID})
	if err != nil {
		return nil, fmt.Errorf("listar propostas: %w", err)
	}
	itens := make([]Proposta, len(linhas))
	for i, l := range linhas {
		itens[i] = paraJSON(l.Proposta, l.DecididaPorNome)
	}
	return itens, nil
}
