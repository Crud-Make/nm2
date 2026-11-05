package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Spec 038-C: apagar a meta do B ou marcar a tarefa do B dá 404 antes de ler o corpo.
func init() {
	fabricas["/v1/metas-financeiras/{id}"] = metaDoB
	fabricas["/v1/tarefas-meta/{id}"] = tarefaDeMetaDoB
}

const metaDoBSQL = `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id)
	INSERT INTO metas_financeiras (tenant_id, periodo, inicio, valor_alvo_centavos)
	SELECT id, 'mensal', '2026-11-01', 100000 FROM t RETURNING `

func metaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, metaDoBSQL+`id`)
}

func tarefaDeMetaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
		m AS (INSERT INTO metas_financeiras (tenant_id, periodo, inicio, valor_alvo_centavos)
			SELECT id, 'mensal', '2026-11-01', 100000 FROM t RETURNING tenant_id, id)
		INSERT INTO tarefas_meta (tenant_id, meta_id, descricao) SELECT tenant_id, id, 'ligar' FROM m RETURNING id`)
}
