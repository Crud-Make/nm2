package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Respostas rápidas (spec 059), como o api/cmd/nm/rotas_respostas_rapidas.go; a do B dá 404 antes de ler o corpo.
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return conversa.RotasRespostasRapidas(b.usuarios.Validador(), b.pool)
	})
	fabricas["/v1/respostas-rapidas/{id}"] = respostaRapidaDoB
}

// respostaRapidaDoB é compartilhada: o admin do A, que mexe em compartilhada, ainda assim recebe 404.
func respostaRapidaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
		u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, 'resposta-' || uuidv7() || '@b.invalid', 'B', 'admin', 'x' FROM t RETURNING tenant_id, id)
		INSERT INTO respostas_rapidas (tenant_id, titulo, texto, criada_por) SELECT tenant_id, 'B', 'texto do B', id FROM u
		RETURNING id`)
}
