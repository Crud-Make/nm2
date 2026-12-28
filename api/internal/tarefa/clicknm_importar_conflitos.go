package tarefa

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Só a interface: a parte B da spec 102 (cenário 10) substitui este arquivo no merge.

// mudancaDosLados são os campos mudados no ClickUp e no NM; os dois não vazios = conflito.
type mudancaDosLados struct{ ClickUp, NM []string }

// mudancasDasTarefas diz, para cada id externo já no mapa, os campos mudados em cada lado desde a última gravação.
func (e *execucao) mudancasDasTarefas(_ context.Context, _ *db.Queries, _ []clickup.Tarefa) (map[string]mudancaDosLados, error) {
	return map[string]mudancaDosLados{}, nil
}

// registrarConflito guarda o conflito aberto da tarefa.
func (e *execucao) registrarConflito(_ context.Context, _ pgx.Tx, _ clickup.Tarefa, _ []string) error {
	return nil
}
