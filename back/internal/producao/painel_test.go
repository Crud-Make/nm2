package producao

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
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
		got, err := ContadorDoPainel(pool)(t.Context(), c.tenant, pgtype.Date{}, pgtype.Date{})
		if err != nil {
			t.Fatal(err)
		}
		if got.EmProducao != c.quer {
			t.Errorf("em produção do %s = %d, quer %d", c.nome, got.EmProducao, c.quer)
		}
	}
}

// Protocoladas conta pela data da transição dentro do período e só do escritório (decisão de 05/11 na 034).
func TestContarProtocoladas_PeriodoEIsolamento(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoTenant(t, pool), novoTenant(t, pool)
	gravarProtocolada(t, pool, a, "now()")
	gravarProtocolada(t, pool, a, "now() - interval '40 days'")
	gravarPeca(t, pool, a, nil, "finalizado")
	gravarProtocolada(t, pool, b, "now()")
	hoje := time.Now().In(time.FixedZone("BRT", -3*3600))
	de := pgtype.Date{Time: hoje.AddDate(0, 0, -29), Valid: true}
	ate := pgtype.Date{Time: hoje.AddDate(0, 0, 1), Valid: true}
	for _, c := range []struct {
		nome    string
		de, ate pgtype.Date
		quer    int
	}{{"30 dias", de, ate, 1}, {"tudo", pgtype.Date{}, pgtype.Date{}, 2}} {
		got, err := ContadorDoPainel(pool)(t.Context(), a, c.de, c.ate)
		if err != nil {
			t.Fatal(err)
		}
		if got.Protocoladas != c.quer {
			t.Errorf("protocoladas em %s = %d, quer %d", c.nome, got.Protocoladas, c.quer)
		}
	}
}

func gravarProtocolada(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, quando string) {
	t.Helper()
	_, err := pool.Exec(t.Context(), `INSERT INTO documentos_producao (tenant_id, tipo, nome, conteudo, status, protocolada_em)
		VALUES ($1, 'peticao', 'Manifestação', 'texto', 'protocolada', `+quando+`)`, tenant)
	if err != nil {
		t.Fatal(err)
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
