package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
)

// Importar do ClickUp (spec 055-K), como o api/cmd/nm/rotas_clicknm_importacoes.go; a importação do B dá 404. O
// cliente aponta para um endereço que não responde: o gate nunca chega ao ClickUp.
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return tarefa.RotasClickNMImportacoes(b.usuarios.Validador(), tarefa.Importacoes{
			Banco: b.pool, Cifra: b.cifra,
			Cliente: func(token string) *clickup.Cliente { return clickup.Novo("http://127.0.0.1:9/api/v2", token) },
		})
	})
	for _, c := range []string{"/v1/clicknm/importacoes/{id}", "/v1/clicknm/importacoes/{id}/retomar", "/v1/clicknm/importacoes/{id}/token",
		"/v1/clicknm/importacoes/{id}/confirmar", "/v1/clicknm/importacoes/{id}/bloqueios"} {
		fabricas[c] = importacaoDoB
	}
	fabricas["/v1/clicknm/importacoes/conflitos/{id}/resolver"] = conflitoDoB
}

func conflitoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
	i AS (INSERT INTO importacoes (tenant_id, fonte, workspace_id, workspace_nome, estado, motivo)
		SELECT id, 'clickup', '9001', 'Workspace B', 'falhou', 'falha' FROM t RETURNING tenant_id, id)
	INSERT INTO importacoes_conflitos (tenant_id, importacao_id, fonte, id_externo, tarefa_id, campos, origem)
	SELECT tenant_id, id, 'clickup', 't1', uuidv7(), '[]', '{}' FROM i RETURNING id`)
}

func importacaoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id)
	INSERT INTO importacoes (tenant_id, fonte, workspace_id, workspace_nome, estado, motivo)
	SELECT id, 'clickup', '9001', 'Workspace B', 'falhou', 'falha' FROM t RETURNING id`)
}
