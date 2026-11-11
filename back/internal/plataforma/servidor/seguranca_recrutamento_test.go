package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/recrutamento"
)

// candidatoDoB cria num escritório novo um candidato e devolve o id dele (spec 048 parte a).
func candidatoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
		u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@b.com', 'B', 'admin', 'h' FROM t RETURNING tenant_id, id)
		INSERT INTO candidatos (tenant_id, nome, whatsapp_e164, vaga, criado_por)
		SELECT tenant_id, 'Candidato B', '+5511999990000', 'vaga', id FROM u RETURNING id`)
}

// entrevistaDoB cria um candidato agendado do B com entrevista transcrita: A recebe 404 em transcrição, avaliação e convite.
func entrevistaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
		c AS (INSERT INTO candidatos (tenant_id, nome, whatsapp_e164, vaga, status)
			SELECT id, 'Candidato B', '+5511999990000', 'vaga', 'agendado' FROM t RETURNING tenant_id, id)
		INSERT INTO entrevistas (tenant_id, candidato_id, inicio, fim, link_reuniao, transcricao)
		SELECT tenant_id, id, now(), now() + interval '1 hour', 'https://meet.example/b', 'Entrevista.' FROM c RETURNING id`)
}

// rotasRecrutamento monta o módulo da spec 048 com o MIDIA_DIR descartável do teste.
func rotasRecrutamento(t *testing.T, pool *pgxpool.Pool, c *cifra.Cifra, v sessao.Validador) []rota.Rota {
	t.Helper()
	rec, err := recrutamento.New(pool, c, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return rec.Rotas(v)
}
