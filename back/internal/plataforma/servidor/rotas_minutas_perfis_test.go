package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Perfis de escrita (spec 056, item 11): ver, editar ou apagar o perfil do B dá 404, igual ao inexistente.
func init() {
	fabricas["/v1/perfis-escrita/{id}"] = perfilEscritaDoB
}

// perfilEscritaDoB grava num escritório novo um perfil de escrita do advogado do B e devolve o perfil.
func perfilEscritaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var id string
	err := pool.QueryRow(t.Context(), `WITH tn AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
		us AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@b.com', 'B', 'admin', 'h' FROM tn RETURNING tenant_id, id)
		INSERT INTO perfis_escrita (tenant_id, dono_id, nome, campos, chave_idempotencia)
		SELECT tenant_id, id, 'Recursos', '{"tom": "técnico", "formalidade": "formal", "extensao": "media"}', uuidv7() FROM us
		RETURNING id`).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}
