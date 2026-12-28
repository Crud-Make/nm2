package testebanco

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"
)

// logo repete sem a espera crescente do River.
type logo struct{}

func (logo) NextRetry(*rivertype.JobRow) time.Time { return time.Now().Add(10 * time.Millisecond) }

// Fila sobe um processo que trabalha só os jobs do tenant, já enfileirados: eles passam para uma fila com o nome dele,
// porque os pacotes dividem o banco e um pegaria o job do outro. Parar (StopAndCancel) é com o teste ou com o fim dele.
func Fila(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, workers *river.Workers) *river.Client[pgx.Tx] {
	t.Helper()
	c, err := river.NewClient(riverpgxv5.New(pool), &river.Config{Workers: workers, RetryPolicy: logo{}, FetchPollInterval: 100 * time.Millisecond,
		Queues: map[string]river.QueueConfig{tenant.String(): {MaxWorkers: 3}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), `UPDATE river_job SET queue = $1 WHERE args->>'tenant_id' = $1`, tenant.String()); err != nil {
		t.Fatal(err)
	}
	if err := c.Start(context.WithoutCancel(t.Context())); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.StopAndCancel(context.Background()) })
	return c
}

// Jobs conta os jobs do tenant no estado dado.
func Jobs(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, estado rivertype.JobState) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM river_job WHERE args->>'tenant_id' = $1 AND state = $2`, tenant.String(), string(estado)).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// EsperarJobs espera n jobs do tenant no estado dado.
func EsperarJobs(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, estado rivertype.JobState, n int) {
	t.Helper()
	for fim := time.Now().Add(10 * time.Second); time.Now().Before(fim); time.Sleep(20 * time.Millisecond) {
		if Jobs(t, pool, tenant, estado) == n {
			return
		}
	}
	t.Fatalf("jobs %s do tenant = %d, quer %d", estado, Jobs(t, pool, tenant, estado), n)
}
