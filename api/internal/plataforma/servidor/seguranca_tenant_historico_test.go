package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Fotografias históricas da spec 094: o A pedindo a fotografia do B dá 404 em todas as rotas com {id}.
func init() {
	for _, c := range []string{"", "/decisao", "/permissoes", "/permissoes/eventos", "/revisao", "/reconciliacao"} {
		fabricas["/v1/historico/fotografias/{id}"+c] = fotografiaHistoricaDoB
	}
}

// fotografiaHistoricaDoB é uma fotografia sintética do B (hashes de mentira no formato que a tabela exige).
func fotografiaHistoricaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, tenantDoBSQL+`INSERT INTO fotografias_historicas (tenant_id, fonte, entidade, nome_arquivo, md5,
		sha256, tamanho_bytes, linhas, ids_distintos, caminho_original)
		SELECT id, 'clickup', 'tarefa', 'gate-b.csv', repeat('a', 32), repeat('b', 64), 1, 0, 0, 'gate/b.csv' FROM t
		RETURNING id`)
}
