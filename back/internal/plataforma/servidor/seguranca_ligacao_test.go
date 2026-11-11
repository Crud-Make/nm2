package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/ligacao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// ligacaoDoB cria num escritório novo uma ligação já pronta e devolve o id dela (spec 050).
func ligacaoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
		u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@b.com', 'B', 'admin', 'h' FROM t RETURNING tenant_id, id),
		c AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome) SELECT tenant_id, 'whatsapp', '5511', 'B' FROM u RETURNING id)
		INSERT INTO ligacoes (tenant_id, contato_id, midia_id, enviado_por, estado, parecer)
		SELECT u.tenant_id, c.id, uuidv7(), u.id, 'pronto', '{"resumo":"x"}' FROM u, c RETURNING id`)
}

// rotasLigacao monta o módulo da spec 050 com o MIDIA_DIR descartável do teste; a IA não roda no gate.
func rotasLigacao(t *testing.T, pool *pgxpool.Pool, c *cifra.Cifra, v sessao.Validador) []rota.Rota {
	t.Helper()
	l, err := ligacao.New(pool, c, t.TempDir(), ligacao.IA{})
	if err != nil {
		t.Fatal(err)
	}
	return l.Rotas(v)
}
