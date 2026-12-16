package eventos

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

type ambiente struct {
	pool             *pgxpool.Pool
	tenantA, tenantB pgtype.UUID
}

func novoAmbiente(t *testing.T) ambiente {
	t.Helper()
	a := ambiente{pool: testebanco.Pool(t)}
	for _, id := range []*pgtype.UUID{&a.tenantA, &a.tenantB} {
		if err := a.pool.QueryRow(t.Context(), `INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`).Scan(id); err != nil {
			t.Fatal(err)
		}
	}
	return a
}

// publicar roda o Publicar numa transação própria, como o caso de uso faria.
func (a ambiente) publicar(ctx context.Context, t *testing.T, tenant pgtype.UUID, e Evento) error {
	t.Helper()
	return pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error { return Publicar(ctx, tx, tenant, e) })
}

func (a ambiente) contar(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := a.pool.QueryRow(t.Context(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (a ambiente) eventoID(t *testing.T, tenant pgtype.UUID, nome Nome) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := a.pool.QueryRow(t.Context(), `SELECT id FROM eventos WHERE tenant_id = $1 AND nome = $2`, tenant, nome).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func (a ambiente) distribuir(t *testing.T, tenant, evento pgtype.UUID, porRegra bool) error {
	t.Helper()
	job := &river.Job[DistribuirArgs]{Args: DistribuirArgs{TenantID: tenant, EventoID: evento, PorRegra: porRegra}}
	return NewDistribuidor(a.pool).Work(t.Context(), job)
}

func (a ambiente) entregar(t *testing.T, tenant, evento pgtype.UUID, assinante string, porRegra bool) error {
	t.Helper()
	job := &river.Job[EntregarArgs]{JobRow: &rivertype.JobRow{Attempt: 1, MaxAttempts: 25},
		Args: EntregarArgs{TenantID: tenant, EventoID: evento, Assinante: assinante, PorRegra: porRegra}}
	return NewEntregador(a.pool).Work(t.Context(), job)
}

func id(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var s string
	if err := pool.QueryRow(t.Context(), "SELECT uuidv7()::text").Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}
