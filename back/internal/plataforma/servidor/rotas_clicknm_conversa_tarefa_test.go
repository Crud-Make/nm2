package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// Conversa e ligações da tarefa do ClickNM (spec 055-B), como o back/cmd/nm/rotas_clicknm_conversa_tarefa.go; a
// tarefa, o comentário ou o anexo do B dá 404.
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return tarefa.RotasClickNMConversa(b.usuarios.Validador(), b.pool, tarefa.Donos{Nomes: b.usuarios.Nomes}, b.midias)
	})
	for _, c := range []string{"comentarios", "anexos", "atividade", "dependencias", "dependencias/{outraId}", "relacoes", "relacoes/{outraId}"} {
		fabricas["/v1/tarefas/{id}/"+c] = tarefaDoB
	}
	fabricas["/v1/clicknm/comentarios/{id}"] = comentarioDoB
	fabricas["/v1/clicknm/comentarios/{id}/reacoes/{emoji}"] = comentarioDoB
	fabricas["/v1/clicknm/anexos/{id}"] = anexoDaTarefaDoB
}

const tarefaDoBSQL = `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
	f AS (INSERT INTO tarefas (tenant_id, descricao, prioridade, origem) SELECT id, 'tarefa B', 'media', 'pessoa' FROM t
	      RETURNING tenant_id, id)`

func comentarioDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, tarefaDoBSQL+`
	INSERT INTO tarefas_comentarios (tenant_id, tarefa_id, texto) SELECT tenant_id, id, 'oi' FROM f RETURNING id`)
}

func anexoDaTarefaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, tarefaDoBSQL+`,
	m AS (INSERT INTO midias (tenant_id, mime, tamanho, sha256, estado) SELECT tenant_id, 'text/plain', 1, 'x', 'disponivel' FROM f
	      RETURNING tenant_id, id)
	INSERT INTO tarefas_anexos (tenant_id, tarefa_id, midia_id, nome) SELECT f.tenant_id, f.id, m.id, 'b.txt' FROM f, m RETURNING id`)
}
