package whatsapp

import (
	"bytes"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/whatsapp/internal/db"
)

// Spec 005: o token de envio de um escritório nunca sai para outro.
func TestCanalDeEnvio_OutroTenantNaoLeNemGrava(t *testing.T) {
	pool := testebanco.Pool(t)
	var a, b pgtype.UUID
	var numero string
	err := pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('A'), ('B') RETURNING id)
		SELECT (array_agg(id ORDER BY id))[1], (array_agg(id ORDER BY id))[2], uuidv7()::text FROM t`).Scan(&a, &b, &numero)
	if err != nil {
		t.Fatal(err)
	}
	_, err = pool.Exec(t.Context(), `INSERT INTO canais_whatsapp (tenant_id, waba_id, phone_number_id, token_hash, verify_token_hash)
		VALUES ($1, 'waba', $2::text, sha256($2::text::bytea), sha256($2::text::bytea))`, a, numero)
	if err != nil {
		t.Fatal(err)
	}
	q := db.New(pool)
	if n, err := q.GravarToken(t.Context(), db.GravarTokenParams{TokenCifrado: []byte("b"), TenantID: b, PhoneNumberID: numero}); err != nil || len(n) != 0 {
		t.Errorf("B gravou o token no número de A: %d, %v", len(n), err)
	}
	if n, err := q.GravarToken(t.Context(), db.GravarTokenParams{TokenCifrado: []byte("a"), TenantID: a, PhoneNumberID: numero}); err != nil || len(n) != 1 {
		t.Fatalf("A grava o próprio token: %d, %v", len(n), err)
	}
	if c, err := q.CanalDeEnvio(t.Context(), a); err != nil || c.PhoneNumberID != numero || !bytes.Equal(c.TokenCifrado, []byte("a")) {
		t.Errorf("A lê o próprio canal: %+v, %v", c, err)
	}
	if _, err := q.CanalDeEnvio(t.Context(), b); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("B leu o canal de A: %v", err)
	}
}
