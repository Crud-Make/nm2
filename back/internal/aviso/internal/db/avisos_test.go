package db_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/aviso/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

func novoTenant(t *testing.T, tx pgx.Tx) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := tx.QueryRow(t.Context(), `INSERT INTO tenants (nome) VALUES ('avisos') RETURNING id`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func abrir(t *testing.T, q *db.Queries, tenant, ref pgtype.UUID) int64 {
	t.Helper()
	n, err := q.AbrirAviso(t.Context(), db.AbrirAvisoParams{
		TenantID: tenant, Tipo: "conexao_caiu", Gravidade: "critico", Titulo: "t", Corpo: "c", RefID: ref,
	})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func preparar(t *testing.T) (pgx.Tx, *db.Queries, pgtype.UUID, pgtype.UUID) {
	t.Helper()
	pool := testebanco.Pool(t)
	tx, err := pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(t.Context()) })
	q := db.New(tx)
	return tx, q, novoTenant(t, tx), novoTenant(t, tx)
}

var semRef = pgtype.UUID{}

func TestAvisosIsolamentoDeTenant(t *testing.T) {
	_, q, a, b := preparar(t)

	if abrir(t, q, a, semRef) != 1 || abrir(t, q, a, semRef) != 0 {
		t.Fatal("dois iguais abertos deveriam virar um")
	}
	if abrir(t, q, b, semRef) != 1 {
		t.Fatal("o tenant B abre o próprio aviso")
	}

	abertos, err := q.ListarAbertosPorGravidade(t.Context(), db.ListarAbertosPorGravidadeParams{TenantID: a, Gravidade: "critico", Limite: 10})
	if err != nil || len(abertos) != 1 || abertos[0].TenantID != a {
		t.Fatalf("tenant A deveria ver só o próprio aviso: %v %v", abertos, err)
	}
	if _, err := q.MudarStatus(t.Context(), db.MudarStatusParams{TenantID: b, ID: abertos[0].ID, Status: "resolvido"}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("tenant B não pode mudar aviso do A: %v", err)
	}
	if n, _ := q.ContarAbertos(t.Context(), a); n != 1 {
		t.Fatalf("contagem do A = %d", n)
	}

	if n, err := q.ResolverTodos(t.Context(), db.ResolverTodosParams{TenantID: a}); err != nil || len(n) != 1 {
		t.Fatalf("resolver todos do A: %d %v", len(n), err)
	}
	if n, _ := q.ContarAbertos(t.Context(), b); n != 1 {
		t.Fatal("resolver todos do A não toca o B")
	}
	resolvidos, err := q.ListarResolvidos(t.Context(), db.ListarResolvidosParams{TenantID: b, Limite: 10})
	if err != nil || len(resolvidos) != 0 {
		t.Fatalf("tenant B não vê resolvido do A: %v %v", resolvidos, err)
	}
}

func TestAvisosDedup(t *testing.T) {
	tx, q, a, _ := preparar(t)
	if abrir(t, q, a, semRef) != 1 || abrir(t, q, a, semRef) != 0 {
		t.Fatal("dois iguais abertos deveriam virar um")
	}
	if n, err := q.ResolverAvisoPorRef(t.Context(), db.ResolverAvisoPorRefParams{TenantID: a, Tipo: "conexao_caiu", RefID: semRef}); err != nil || len(n) != 1 {
		t.Fatalf("resolver por ref: %d %v", len(n), err)
	}
	if abrir(t, q, a, semRef) != 1 {
		t.Fatal("resolvido + novo igual deveriam ser dois")
	}

	if _, err := tx.Exec(t.Context(), "SAVEPOINT reabrir"); err != nil {
		t.Fatal(err)
	}
	resolvidos, err := q.ListarResolvidos(t.Context(), db.ListarResolvidosParams{TenantID: a, Limite: 10})
	if err != nil || len(resolvidos) != 1 {
		t.Fatalf("resolvidos do A: %v %v", resolvidos, err)
	}
	_, err = q.MudarStatus(t.Context(), db.MudarStatusParams{TenantID: a, ID: resolvidos[0].ID, Status: "aberto"})
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		t.Fatalf("reabrir com igual aberto deveria dar 23505: %v", err)
	}
	if _, err = tx.Exec(t.Context(), "ROLLBACK TO SAVEPOINT reabrir"); err != nil {
		t.Fatal(err)
	}

}
