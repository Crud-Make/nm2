package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// Tarefa completa do ClickNM (spec 055-B, parte B1), como o back/cmd/nm/rotas_clicknm_tarefa.go; o recurso do B dá 404.
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return tarefa.RotasClickNMTarefa(b.usuarios.Validador(), b.pool, tarefa.Donos{Nomes: b.usuarios.Nomes})
	})
	for _, c := range []string{"/v1/clicknm/tarefas/{id}", "/v1/tarefas/{id}/subtarefas", "/v1/tarefas/{id}/duplicar", "/v1/tarefas/{id}/checklists"} {
		fabricas[c] = tarefaDoB
	}
	fabricas["/v1/clicknm/checklists/{id}"] = checklistDoB
	fabricas["/v1/clicknm/checklists/{id}/itens"] = checklistDoB
	fabricas["/v1/clicknm/checklist-itens/{id}"] = itemChecklistDoB
	fabricas["/v1/clicknm/espacos/{id}/tags"] = espacoClickNMDoB
	fabricas["/v1/clicknm/tags/{id}"] = tagDoB
	fabricas["/v1/clicknm/tipos-tarefa/{id}"] = tipoTarefaDoB
}

const checklistDoBSQL = `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
	ta AS (INSERT INTO tarefas (tenant_id, descricao, prioridade, origem) SELECT id, 'tarefa B', 'media', 'pessoa' FROM t RETURNING tenant_id, id),
	c AS (INSERT INTO checklists (tenant_id, tarefa_id, nome, ordem) SELECT tenant_id, id, 'Checklist B', 'a' FROM ta RETURNING tenant_id, id)`

func checklistDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, checklistDoBSQL+` SELECT id FROM c`)
}

func itemChecklistDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, checklistDoBSQL+`
	INSERT INTO checklist_itens (tenant_id, checklist_id, texto, ordem) SELECT tenant_id, id, 'item B', 'a' FROM c RETURNING id`)
}

func tagDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, espacoDoBSQL+`
	INSERT INTO tags_tarefa (tenant_id, espaco_id, nome, cor) SELECT tenant_id, id, 'tag B', '#112233' FROM e RETURNING id`)
}

func tipoTarefaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id)
	INSERT INTO tipos_tarefa (tenant_id, nome) SELECT id, 'tipo B' FROM t RETURNING id`)
}
