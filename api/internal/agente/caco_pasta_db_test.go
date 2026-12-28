package agente

import (
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 100, item D: o Desfazer de vincular_tarefa_a_pasta solta a tarefa e a subtarefa daquele cliente.
func TestCacoDesfazer_VincularTarefaAPasta(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	var tenant, cliente, tar, sub pgtype.UUID
	for _, q := range []struct {
		sql  string
		dest *pgtype.UUID
		args []any
	}{
		{`INSERT INTO tenants (nome) VALUES ('t') RETURNING id`, &tenant, nil},
		{`INSERT INTO clientes (tenant_id, nome, processamento_autorizado) VALUES ($1, 'X', true) RETURNING id`, &cliente, []any{&tenant}},
		{`INSERT INTO tarefas (tenant_id, descricao, origem, cliente_id) VALUES ($1, 'T', 'pessoa', $2) RETURNING id`, &tar, []any{&tenant, &cliente}},
		{`INSERT INTO tarefas (tenant_id, descricao, origem, cliente_id, tarefa_pai_id) VALUES ($1, 'S', 'pessoa', $2, $3) RETURNING id`,
			&sub, []any{&tenant, &cliente, &tar}},
	} {
		if err := pool.QueryRow(ctx, q.sql, q.args...).Scan(q.dest); err != nil {
			t.Fatal(err)
		}
	}
	id, err := db.New(pool).InserirCacoAcaoFeita(ctx, db.InserirCacoAcaoFeitaParams{TenantID: tenant, Tipo: "vincular_tarefa_a_pasta",
		Alvo: tar.String(), Resumo: "Liguei", CriadoID: tar, ClienteID: cliente})
	if err != nil {
		t.Fatal(err)
	}
	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		a, err := db.New(tx).DesfazerCacoAcao(ctx, db.DesfazerCacoAcaoParams{TenantID: tenant, ID: id})
		if err != nil {
			return err
		}
		return cacoDesfazerCriado(ctx, tx, sessao.Identidade{TenantID: tenant}, a)
	}); err != nil {
		t.Fatal(err)
	}
	var ligadas int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM tarefas WHERE tenant_id = $1 AND cliente_id IS NOT NULL`, tenant).Scan(&ligadas); err != nil || ligadas != 0 {
		t.Fatalf("depois do Desfazer: ligadas = %d, err = %v", ligadas, err)
	}
}

// O Desfazer de quem não vê a subtarefa privada solta a tarefa e deixa a subtarefa como está; o do membro solta as duas.
func TestCacoDesfazer_VincularNaoMexeNaSubtarefaPrivada(t *testing.T) {
	a := novasAcoesDoCaco(t)
	cliente := a.id(t, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'X') RETURNING id`, a.tenant)
	mae := a.id(t, `INSERT INTO tarefas (tenant_id, descricao, origem) VALUES ($1, 'mãe', 'pessoa') RETURNING id`, a.tenant)
	for _, c := range []struct {
		nome        string
		quem        sessao.Identidade
		soltaSigilo bool
	}{{"de fora", a.fora, false}, {"membro", a.membro, true}, {"gestor", a.gestor, true},
		{"admin", sessao.Identidade{TenantID: a.tenant, Papel: sessao.Admin}, true}} {
		if _, err := a.pool.Exec(t.Context(), `UPDATE tarefas SET cliente_id = $2, tarefa_pai_id = CASE WHEN id = $4 THEN $3::uuid END
			WHERE tenant_id = $1 AND id IN ($3, $4)`, a.tenant, cliente, mae, a.privada); err != nil {
			t.Fatal(err)
		}
		acao := a.id(t, `INSERT INTO caco_acoes (tenant_id, rodada_id, tipo, alvo, chave, resumo, criado_id, cliente_id)
			VALUES ($1, uuidv7(), 'vincular_tarefa_a_pasta', $2::text, uuidv7()::text, 'Liguei', $2::uuid, $3) RETURNING id`, a.tenant, mae.String(), cliente)
		if w := a.pedir(t, cacoDesfazer(a.pool), c.quem, acao); w.Code != http.StatusNoContent {
			t.Fatalf("%s: %d %s", c.nome, w.Code, w.Body)
		}
		var maeSolta, privadaSolta bool
		if err := a.pool.QueryRow(t.Context(), `SELECT (SELECT cliente_id IS NULL FROM tarefas WHERE id = $1),
			(SELECT cliente_id IS NULL FROM tarefas WHERE id = $2)`, mae, a.privada).Scan(&maeSolta, &privadaSolta); err != nil {
			t.Fatal(err)
		}
		if !maeSolta || privadaSolta != c.soltaSigilo {
			t.Errorf("%s: mãe solta = %v, subtarefa privada solta = %v (quer %v)", c.nome, maeSolta, privadaSolta, c.soltaSigilo)
		}
	}
}
