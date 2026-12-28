package main

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// escritorioComNomes cria um tenant com um usuário, um espaço vivo, um na lixeira e um cliente.
func escritorioComNomes(t *testing.T, pool *pgxpool.Pool, nome string) (tenant, usuario, espaco, lixeira, cliente pgtype.UUID) {
	t.Helper()
	ctx := t.Context()
	um := func(dest *pgtype.UUID, sql string, args ...any) {
		if err := pool.QueryRow(ctx, sql, args...).Scan(dest); err != nil {
			t.Fatal(err)
		}
	}
	um(&tenant, `INSERT INTO tenants (nome) VALUES ($1) RETURNING id`, nome)
	um(&usuario, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@x.com', 'Usuário ' || $2::text, 'admin', 'h') RETURNING id`, tenant, nome)
	um(&espaco, `INSERT INTO espacos (tenant_id, nome, ordem) VALUES ($1, 'Espaço ' || $2::text, 'a') RETURNING id`, tenant, nome)
	um(&lixeira, `INSERT INTO espacos (tenant_id, nome, ordem, apagado_em) VALUES ($1, 'Lixo', 'b', now()) RETURNING id`, tenant)
	um(&cliente, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Cliente ' || $2::text) RETURNING id`, tenant, nome)
	return tenant, usuario, espaco, lixeira, cliente
}

// As fontes de nome do historico leem só o tenant pedido: id de outro escritório, espaço na lixeira e cliente
// excluído não voltam (o historico os mostra nulos).
func TestFontesDeNomesDoHistoricoIsolamTenant(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	ta, ua, ea, lixo, ca := escritorioComNomes(t, pool, "A")
	_, ub, eb, _, cb := escritorioComNomes(t, pool, "B")
	var excluido pgtype.UUID
	if err := pool.QueryRow(ctx, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Sai') RETURNING id`, ta).Scan(&excluido); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM clientes WHERE tenant_id = $1 AND id = $2`, ta, excluido); err != nil {
		t.Fatal(err)
	}
	f := fontesDoHistorico(pool, nil)
	us, err := f.NomesDeUsuarios(ctx, ta, []pgtype.UUID{ua, ub})
	if err != nil || len(us) != 1 || us[ua] != "Usuário A" {
		t.Fatalf("usuários = %v (%v)", us, err)
	}
	es, err := f.NomesDeEspacos(ctx, ta, []pgtype.UUID{ea, eb, lixo})
	if err != nil || len(es) != 1 || es[ea] != "Espaço A" {
		t.Fatalf("espaços = %v (%v)", es, err)
	}
	cs, err := f.NomesDeClientes(ctx, ta, []pgtype.UUID{ca, cb, excluido})
	if err != nil || len(cs) != 1 || cs[ca] != "Cliente A" {
		t.Fatalf("clientes = %v (%v)", cs, err)
	}
	if vazio, err := f.NomesDeClientes(ctx, ta, nil); err != nil || len(vazio) != 0 {
		t.Fatalf("sem ids = %v (%v)", vazio, err)
	}
}
