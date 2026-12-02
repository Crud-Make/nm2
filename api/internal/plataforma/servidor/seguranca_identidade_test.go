package servidor

import (
	"strconv"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// versaoIdentidadeDoB grava num escritório novo uma versão da identidade (spec 062) e devolve o número dela.
func versaoIdentidadeDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var versao int32
	err := pool.QueryRow(t.Context(), `WITH tn AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
		us AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@gate.invalid', 'B', 'admin', 'x' FROM tn RETURNING tenant_id, id)
		INSERT INTO identidades_escritorio (tenant_id, versao, texto, criado_por)
		SELECT tenant_id, 987654, 'Identidade do escritório B', id FROM us RETURNING versao`).Scan(&versao)
	if err != nil {
		t.Fatal(err)
	}
	return strconv.Itoa(int(versao))
}
