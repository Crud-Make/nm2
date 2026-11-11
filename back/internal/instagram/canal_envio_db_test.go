package instagram

import (
	"bytes"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/instagram/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 005: o token de envio de um escritório nunca sai para outro.
func TestCanalDeEnvio_OutroTenantNaoLeNemGrava(t *testing.T) {
	pool := testebanco.Pool(t)
	var a, b pgtype.UUID
	var conta string
	err := pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('A'), ('B') RETURNING id)
		SELECT (array_agg(id ORDER BY id))[1], (array_agg(id ORDER BY id))[2], uuidv7()::text FROM t`).Scan(&a, &b, &conta)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), `INSERT INTO canais_instagram (tenant_id, ig_conta_id) VALUES ($1, $2)`, a, conta); err != nil {
		t.Fatal(err)
	}
	q := db.New(pool)
	if n, err := q.GravarToken(t.Context(), db.GravarTokenParams{TokenCifrado: []byte("b"), TenantID: b, IgContaID: conta}); err != nil || len(n) != 0 {
		t.Errorf("B gravou o token na conta de A: %d, %v", len(n), err)
	}
	if n, err := q.GravarToken(t.Context(), db.GravarTokenParams{TokenCifrado: []byte("a"), TenantID: a, IgContaID: conta}); err != nil || len(n) != 1 {
		t.Fatalf("A grava o próprio token: %d, %v", len(n), err)
	}
	if c, err := q.CanalDeEnvio(t.Context(), a); err != nil || c.IgContaID != conta || !bytes.Equal(c.TokenCifrado, []byte("a")) {
		t.Errorf("A lê o próprio canal: %+v, %v", c, err)
	}
	if _, err := q.CanalDeEnvio(t.Context(), b); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("B leu o canal de A: %v", err)
	}
}
