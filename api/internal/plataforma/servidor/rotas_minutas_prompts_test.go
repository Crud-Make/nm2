package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PDF da minuta e prompts salvos (spec 056, itens 20 e 25): a minuta e o prompt do B dão 404, igual ao inexistente.
func init() {
	fabricas["/v1/minutas/{id}/pdf"] = minutaDoB
	fabricas["/v1/prompts-minuta/{id}"] = promptDoB
}

// promptDoB grava num escritório novo um prompt compartilhado do advogado do B e devolve o prompt.
func promptDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var id string
	err := pool.QueryRow(t.Context(), `WITH tn AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
		us AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@b.com', 'B', 'admin', 'h' FROM tn RETURNING tenant_id, id)
		INSERT INTO prompts_minuta (tenant_id, dono_id, nome, texto, modo, escopo, chave_idempotencia)
		SELECT tenant_id, id, 'Contestação', 'Escreva a contestação', 'minuta', 'compartilhado', uuidv7() FROM us
		RETURNING id`).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}
