package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/meta"
)

// Metas do ClickNM (spec 055-H), como o api/cmd/nm/rotas_clicknm_metas.go; a pasta, a meta e o alvo do B dão 404 antes
// de ler o corpo.
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return meta.RotasClickNMMetas(b.usuarios.Validador(), b.pool, tarefa.Donos{Nomes: b.usuarios.Nomes})
	})
	fabricas["/v1/clicknm/metas/pastas/{id}"] = pastaMetasDoB
	fabricas["/v1/clicknm/metas/{id}"] = metaClickNMDoB
	fabricas["/v1/clicknm/metas/{id}/alvos"] = metaClickNMDoB
	fabricas["/v1/clicknm/metas/alvos/{id}"] = alvoMetaDoB
	fabricas["/v1/clicknm/metas/alvos/{id}/atualizar"] = alvoMetaDoB
}

const metaClickNMDoBSQL = `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
	m AS (INSERT INTO metas (tenant_id, numero, nome) SELECT id, 1, 'Meta B' FROM t RETURNING tenant_id, id)`

func pastaMetasDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id)
	INSERT INTO metas_pastas (tenant_id, nome, ordem) SELECT id, 'Pasta B', 0 FROM t RETURNING id`)
}

func metaClickNMDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, metaClickNMDoBSQL+` SELECT id FROM m`)
}

func alvoMetaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, metaClickNMDoBSQL+`
	INSERT INTO metas_alvos (tenant_id, meta_id, nome, tipo, ordem, inicio, alvo, atual)
	SELECT tenant_id, id, 'Alvo B', 'numero', 0, 0, 10, 0 FROM m RETURNING id`)
}
