package agente

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 096, item D: o Desfazer de vincular_tarefa_a_pasta solta a tarefa e a subtarefa daquele cliente.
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
		return cacoDesfazerCriado(ctx, tx, a)
	}); err != nil {
		t.Fatal(err)
	}
	var ligadas int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM tarefas WHERE tenant_id = $1 AND cliente_id IS NOT NULL`, tenant).Scan(&ligadas); err != nil || ligadas != 0 {
		t.Fatalf("depois do Desfazer: ligadas = %d, err = %v", ligadas, err)
	}
}
