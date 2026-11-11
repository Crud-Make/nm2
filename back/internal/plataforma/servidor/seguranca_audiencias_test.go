package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/audiencia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// audienciaDoB cria tenant, cliente e audiência do escritório B (spec 033-A, cenário 13).
func audienciaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
		u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@gate.local', 'B', 'atendente', 'x' FROM t RETURNING id, tenant_id),
		c AS (INSERT INTO clientes (tenant_id, nome) SELECT id, 'cliente B' FROM t RETURNING id, tenant_id)
		INSERT INTO audiencias (tenant_id, cliente_id, tipo, data_hora, criado_por)
		SELECT c.tenant_id, c.id, 'una', now(), u.id FROM c, u RETURNING id`)
}

// itemBaremaDoB cria um item do barema numa audiência do B.
func itemBaremaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	audiencia := audienciaDoB(t, pool)
	return idDoB(t, pool, `INSERT INTO itens_barema_audiencia (tenant_id, audiencia_id, categoria, rotulo, ordem)
		SELECT tenant_id, id, 'geral', 'item B', 1 FROM audiencias WHERE id = '`+audiencia+`' RETURNING id`)
}

// testemunhaDoB cria uma testemunha numa audiência do B (spec 033-B).
func testemunhaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	audiencia := audienciaDoB(t, pool)
	return idDoB(t, pool, `INSERT INTO testemunhas_audiencia (tenant_id, audiencia_id, nome, criado_por)
		SELECT tenant_id, id, 'testemunha B', criado_por FROM audiencias WHERE id = '`+audiencia+`' RETURNING id`)
}

// rotasPautas monta a importação de pauta (spec 033-D) com o MIDIA_DIR descartável do teste.
func rotasPautas(t *testing.T, pool *pgxpool.Pool, c *cifra.Cifra, v sessao.Validador) []rota.Rota {
	t.Helper()
	p, err := audiencia.NovoPautas(pool, c, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return p.Rotas(v)
}
