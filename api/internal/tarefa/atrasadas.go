package tarefa

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// TarefaAtrasada é uma tarefa não concluída com prazo (ou, sem prazo, início) já passado.
type TarefaAtrasada struct {
	ID            pgtype.UUID
	Descricao     string
	ResponsavelID pgtype.UUID
	Vencida       time.Time
}

// shortcut: SQL direto porque o sqlc não está na máquina; vira query em queries.sql na próxima geração.
const sqlAtrasadas = `SELECT id, descricao, responsavel_id, coalesce(prazo, inicio) FROM tarefas
WHERE tenant_id = $1 AND status <> 'concluida' AND arquivada_em IS NULL AND coalesce(prazo, inicio) < now()
ORDER BY coalesce(prazo, inicio) LIMIT $2`

// Atrasadas lista as tarefas atrasadas do tenant, a mais vencida primeiro (rodada do Caco, spec 078).
func Atrasadas(ctx context.Context, b Banco, tenant pgtype.UUID, limite int) ([]TarefaAtrasada, error) {
	linhas, err := b.Query(ctx, sqlAtrasadas, tenant, limite)
	if err != nil {
		return nil, fmt.Errorf("listar tarefas atrasadas: %w", err)
	}
	ts, err := pgx.CollectRows(linhas, pgx.RowToStructByPos[TarefaAtrasada])
	if err != nil {
		return nil, fmt.Errorf("ler tarefas atrasadas: %w", err)
	}
	return ts, nil
}
