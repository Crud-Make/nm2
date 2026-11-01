package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// honorarioSQL cria tenant, contato, honorário e uma parcela aberta do escritório B (spec 038-A).
const honorarioSQL = `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
	c AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome) SELECT id, 'whatsapp', '5500000000001', 'B' FROM t RETURNING tenant_id, id),
	h AS (INSERT INTO honorarios (tenant_id, contato_id, descricao, valor_total_centavos, forma)
		SELECT tenant_id, id, 'honorário B', 1000, 'avista' FROM c RETURNING tenant_id, id),
	p AS (INSERT INTO parcelas_honorario (tenant_id, honorario_id, numero, valor_centavos, vencimento)
		SELECT tenant_id, id, 1, 1000, current_date FROM h RETURNING id)
	`

func honorarioDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, honorarioSQL+`SELECT h.id FROM h, p`)
}

func parcelaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, honorarioSQL+`SELECT p.id FROM p`)
}
