package controladoria

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Cenários 1, 4, 12, 14 e 43 da spec 031-A contra o Postgres.

func novoTenant(t *testing.T, pool *pgxpool.Pool) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO tenants (nome) VALUES ('Escritório de teste') RETURNING id`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func criar(t *testing.T, q *db.Queries, tenant pgtype.UUID, nome, chave string) db.CriarClienteRow {
	t.Helper()
	c, err := q.CriarCliente(t.Context(), db.CriarClienteParams{
		TenantID: tenant, Nome: nome, ChaveIdempotencia: pgtype.Text{String: chave, Valid: chave != ""},
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestClientes_TenantANaoLeB(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	a, b := novoTenant(t, pool), novoTenant(t, pool)
	criar(t, q, a, "Ana", "")
	doB := criar(t, q, b, "Bruno", "")

	lista, err := q.ListarClientes(t.Context(), db.ListarClientesParams{TenantID: a, Limite: 12})
	if err != nil {
		t.Fatal(err)
	}
	if len(lista) != 1 || lista[0].Nome != "Ana" {
		t.Fatalf("tenant A listou %+v", lista)
	}
	if _, err := q.BuscarCliente(t.Context(), db.BuscarClienteParams{TenantID: a, ID: doB.ID}); err == nil {
		t.Fatal("tenant A leu a pasta do B")
	}
	if n, err := q.ArquivarCliente(t.Context(), db.ArquivarClienteParams{TenantID: a, ID: doB.ID}); err != nil || n != 0 {
		t.Fatalf("tenant A arquivou a pasta do B: %d, %v", n, err)
	}
	r, err := q.ResumirClientes(t.Context(), a)
	if err != nil || r.Total != 1 {
		t.Fatalf("resumo do A: %+v, %v", r, err)
	}
}

func TestClientes_ListaFiltraBuscaEPagina(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	tenant := novoTenant(t, pool)
	for _, nome := range []string{"Carla", "ana", "Bia"} {
		criar(t, q, tenant, nome, "")
	}
	concluida := criar(t, q, tenant, "Davi", "")
	if _, err := pool.Exec(t.Context(), `UPDATE clientes SET status = 'concluido' WHERE id = $1`, concluida.ID); err != nil {
		t.Fatal(err)
	}

	pagina, err := q.ListarClientes(t.Context(), db.ListarClientesParams{TenantID: tenant, Limite: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(pagina) != 2 || pagina[0].Nome != "ana" || pagina[0].Total != 4 {
		t.Fatalf("primeira página: %+v", pagina)
	}
	busca, err := q.ListarClientes(t.Context(), db.ListarClientesParams{
		TenantID: tenant, Busca: pgtype.Text{String: "ANA", Valid: true}, Limite: 12,
	})
	if err != nil || len(busca) != 1 || busca[0].Nome != "ana" {
		t.Fatalf("busca: %+v, %v", busca, err)
	}
	ativas, err := q.ListarClientes(t.Context(), db.ListarClientesParams{TenantID: tenant, SomenteAtivas: true, Limite: 12})
	if err != nil || len(ativas) != 3 {
		t.Fatalf("ativas: %d, %v", len(ativas), err)
	}
	if ativas[0].Status != "falta_documento" {
		t.Fatalf("pasta nova nasceu em %q", ativas[0].Status)
	}
	conferirResumo(t, q, tenant)
}

func TestClientes_MesmaChaveDevolveAMesmaPasta(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	tenant := novoTenant(t, pool)
	primeira := criar(t, q, tenant, "Eva", "chave-1")
	segunda := criar(t, q, tenant, "Eva", "chave-1")
	if primeira.ID != segunda.ID {
		t.Fatal("a mesma chave criou duas pastas")
	}
}

func TestClientes_ArquivarSomeDaListaEUmaVezSo(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	tenant := novoTenant(t, pool)
	c := criar(t, q, tenant, "Fábio", "")
	for i, esperado := range []int64{1, 0} {
		n, err := q.ArquivarCliente(t.Context(), db.ArquivarClienteParams{TenantID: tenant, ID: c.ID})
		if err != nil || n != esperado {
			t.Fatalf("arquivar #%d: %d, %v", i+1, n, err)
		}
	}
	lista, err := q.ListarClientes(t.Context(), db.ListarClientesParams{TenantID: tenant, Limite: 12})
	if err != nil || len(lista) != 0 {
		t.Fatalf("arquivada na lista: %+v, %v", lista, err)
	}
}

func conferirResumo(t *testing.T, q *db.Queries, tenant pgtype.UUID) {
	t.Helper()
	resumo, err := q.ResumirClientes(t.Context(), tenant)
	if err != nil || resumo.Total != 4 || resumo.Ativas != 3 {
		t.Fatalf("resumo: %+v, %v", resumo, err)
	}
}

// A lista leva o selo de processamento travado: o seletor do histórico depende dele (spec 094).
func TestClientes_ListaLevaProcessamentoAutorizado(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	tenant := novoTenant(t, pool)
	livre := criar(t, q, tenant, "Ana", "")
	travado := criar(t, q, tenant, "Bia", "")
	if _, err := pool.Exec(t.Context(), `UPDATE clientes SET processamento_autorizado = false WHERE id = $1`, travado.ID); err != nil {
		t.Fatal(err)
	}
	lista, err := q.ListarClientes(t.Context(), db.ListarClientesParams{TenantID: tenant, Limite: 10})
	if err != nil || len(lista) != 2 {
		t.Fatalf("lista: %+v, %v", lista, err)
	}
	for _, c := range lista {
		if want := c.ID != travado.ID; c.ProcessamentoAutorizado != want {
			t.Fatalf("cliente %v: processamentoAutorizado=%v, quer %v (livre=%v)", c.Nome, c.ProcessamentoAutorizado, want, livre.ID)
		}
	}
}
