package db_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
)

func publicarIdentidade(t *testing.T, q *db.Queries, tenant, por pgtype.UUID, texto string) int32 {
	t.Helper()
	if err := q.DespublicarIdentidade(t.Context(), tenant); err != nil {
		t.Fatal(err)
	}
	r, err := q.InserirIdentidadePublicada(t.Context(), db.InserirIdentidadePublicadaParams{
		TenantID: tenant, Texto: texto, CriadoPor: por})
	if err != nil {
		t.Fatal(err)
	}
	return r.Versao
}

// Spec 062: publicar numera em sequência, a anterior deixa de valer e o histórico vem da mais nova.
func TestIdentidadePublicar(t *testing.T) {
	tx, q, a, _ := preparar(t)
	ana := admin(t, tx, a)

	if _, err := q.LerIdentidadePublicada(t.Context(), a); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("sem identidade, sem linha: %v", err)
	}
	if v := publicarIdentidade(t, q, a, ana, "primeira identidade"); v != 1 {
		t.Fatalf("primeira versão: %d", v)
	}
	if v := publicarIdentidade(t, q, a, ana, "segunda identidade"); v != 2 {
		t.Fatalf("segunda versão: %d", v)
	}
	pub, err := q.LerIdentidadePublicada(t.Context(), a)
	if err != nil || pub.Versao != 2 || pub.Texto != "segunda identidade" {
		t.Fatalf("vale a última publicada: %+v %v", pub, err)
	}
	lista, err := q.ListarIdentidades(t.Context(), a)
	if err != nil || len(lista) != 2 || lista[0].Versao != 2 || lista[1].Publicada || lista[0].CriadoPor != "Ana" {
		t.Fatalf("histórico: %+v %v", lista, err)
	}
	v1, err := q.BuscarIdentidade(t.Context(), db.BuscarIdentidadeParams{TenantID: a, Versao: 1})
	if err != nil || v1.Texto != "primeira identidade" {
		t.Fatalf("versão 1: %+v %v", v1, err)
	}
}

// Único parcial: duas publicadas no mesmo tenant não passam.
func TestIdentidadeUmaPublicada(t *testing.T) {
	tx, q, a, _ := preparar(t)
	ana := admin(t, tx, a)
	publicarIdentidade(t, q, a, ana, "primeira identidade")

	if _, err := tx.Exec(t.Context(), "SAVEPOINT s"); err != nil {
		t.Fatal(err)
	}
	_, err := q.InserirIdentidadePublicada(t.Context(), db.InserirIdentidadePublicadaParams{
		TenantID: a, Texto: "sem despublicar", CriadoPor: ana})
	if err == nil {
		t.Fatal("duas publicadas no tenant")
	}
	if _, err := tx.Exec(t.Context(), "ROLLBACK TO SAVEPOINT s"); err != nil {
		t.Fatal(err)
	}
}

// Isolamento: o tenant A nunca lê a identidade do B, nem por versão.
func TestIdentidadeIsolada(t *testing.T) {
	tx, q, a, b := preparar(t)
	publicarIdentidade(t, q, b, admin(t, tx, b), "identidade do B")
	publicarIdentidade(t, q, a, admin(t, tx, a), "identidade do A")

	pub, err := q.LerIdentidadePublicada(t.Context(), a)
	if err != nil || pub.Texto != "identidade do A" || pub.Versao != 1 {
		t.Fatalf("A lê só a sua, numerada à parte: %+v %v", pub, err)
	}
	lista, err := q.ListarIdentidades(t.Context(), a)
	if err != nil || len(lista) != 1 || lista[0].Texto != "identidade do A" {
		t.Fatalf("lista de A: %+v %v", lista, err)
	}
	if err := q.DespublicarIdentidade(t.Context(), a); err != nil {
		t.Fatal(err)
	}
	if _, err := q.BuscarIdentidade(t.Context(), db.BuscarIdentidadeParams{TenantID: a, Versao: 1}); err != nil {
		t.Fatal(err)
	}
	if pub, err := q.LerIdentidadePublicada(t.Context(), b); err != nil || pub.Texto != "identidade do B" {
		t.Fatalf("despublicar em A não toca B: %+v %v", pub, err)
	}
}
