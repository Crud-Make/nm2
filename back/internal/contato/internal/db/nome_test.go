package db_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/contato/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 018: o nome dito na conversa só preenche contato sem nome, e só do próprio tenant.
func TestPreencherNomeSeVazio(t *testing.T) {
	tx, err := testebanco.Pool(t).Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(t.Context()) })
	q := db.New(tx)

	var a, b, contato pgtype.UUID
	err = tx.QueryRow(t.Context(), `WITH ta AS (INSERT INTO tenants (nome) VALUES ('a') RETURNING id),
		tb AS (INSERT INTO tenants (nome) VALUES ('b') RETURNING id),
		ct AS (INSERT INTO contatos (tenant_id, canal, id_externo) SELECT id, 'whatsapp', uuidv7()::text FROM ta RETURNING id)
		SELECT ta.id, tb.id, ct.id FROM ta, tb, ct`).Scan(&a, &b, &contato)
	if err != nil {
		t.Fatal(err)
	}

	preencher := func(tenant pgtype.UUID, nome string) int64 {
		n, err := q.PreencherNomeSeVazio(t.Context(), db.PreencherNomeSeVazioParams{TenantID: tenant, ID: contato, Nome: nome})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if preencher(b, "Intruso") != 0 {
		t.Fatal("tenant B não preenche o contato do A")
	}
	if preencher(a, "Ana") != 1 {
		t.Fatal("contato sem nome recebe o nome")
	}
	if preencher(a, "Outra") != 0 {
		t.Fatal("contato com nome fica como está")
	}
}
