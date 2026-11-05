package producao

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Em produção conta só a peça em rascunho começada de uma movimentação, e cada escritório vê só as suas
// (042 cenário 8, 034 cenário 25).
func TestContarEmProducao_RegraEIsolamento(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoTenant(t, pool), novoTenant(t, pool)
	movA, movB := movimentoDoPainel(t, pool, a), movimentoDoPainel(t, pool, b)
	gravarPeca(t, pool, a, &movA, "rascunho")
	gravarPeca(t, pool, a, &movA, "finalizado")
	gravarPeca(t, pool, a, nil, "rascunho")
	gravarPeca(t, pool, b, &movB, "rascunho")
	gravarPeca(t, pool, b, &movB, "rascunho")
	for _, c := range []struct {
		nome   string
		tenant pgtype.UUID
		quer   int
	}{{"A", a, 1}, {"B", b, 2}} {
		got, err := ContadorDoPainel(pool)(t.Context(), c.tenant)
		if err != nil {
			t.Fatal(err)
		}
		if got != c.quer {
			t.Errorf("em produção do %s = %d, quer %d", c.nome, got, c.quer)
		}
	}
}

func movimentoDoPainel(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := pool.QueryRow(t.Context(), `WITH p AS (INSERT INTO processos (tenant_id, numero_cnj)
		VALUES ($1, '00000000000008050001') RETURNING id)
		INSERT INTO movimentacoes (tenant_id, processo_id, origem, email_id_externo, remetente, assunto, recebido_em,
		data_movimento, texto) SELECT $1, p.id, 'email', uuidv7()::text, 'a@b', 'assunto', now(), current_date, 'texto'
		FROM p RETURNING id`, tenant).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func gravarPeca(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, mov *pgtype.UUID, status string) {
	t.Helper()
	_, err := pool.Exec(t.Context(), `INSERT INTO documentos_producao (tenant_id, tipo, nome, movimentacao_id, conteudo, status)
		VALUES ($1, 'peticao', 'Manifestação', $2, 'texto', $3)`, tenant, mov, status)
	if err != nil {
		t.Fatal(err)
	}
}
