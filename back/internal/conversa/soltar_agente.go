package conversa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
)

// SoltarConversasDoAgente devolve ao Atendimento geral as conversas do agente arquivado, na transação de quem
// arquiva (spec 029, cenário 6); diz quantas soltou.
func SoltarConversasDoAgente(ctx context.Context, tx pgx.Tx, tenant, agente pgtype.UUID) (int64, error) {
	n, err := db.New(tx).SoltarConversasDoAgente(ctx, db.SoltarConversasDoAgenteParams{TenantID: tenant, AgenteID: agente})
	if err != nil {
		return 0, fmt.Errorf("soltar conversas do agente: %w", err)
	}
	return n, nil
}
