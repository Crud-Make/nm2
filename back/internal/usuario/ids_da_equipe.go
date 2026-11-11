package usuario

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/usuario/internal/db"
)

// IDsDaEquipe devolve os ids da equipe ativa do tenant (a conversa da pasta do chat põe todos, spec 041 item 26).
func (m *Modulo) IDsDaEquipe(ctx context.Context, tenantID pgtype.UUID) ([]pgtype.UUID, error) {
	linhas, err := db.New(m.pool).ListarEquipe(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("listar equipe: %w", err)
	}
	ids := make([]pgtype.UUID, 0, len(linhas))
	for _, l := range linhas {
		ids = append(ids, l.ID)
	}
	return ids, nil
}
