package testebanco

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Eventos conta os eventos do barramento (spec 043) com esse nome no tenant, para o teste do caso de uso conferir
// que a mudança publicou.
func Eventos(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, nome string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND nome = $2`, tenant, nome).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
