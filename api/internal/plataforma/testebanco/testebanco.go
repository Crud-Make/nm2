// Package testebanco dá aos testes um Postgres de verdade, com as migrations aplicadas uma vez por processo.
// Cada teste cria os próprios dados (tenant, canal) e confere só o que criou, então os testes não se pisam.
package testebanco

import (
	"context"
	"os"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/migrations"
)

var (
	migrarUmaVez sync.Once
	errMigrar    error
)

// URL devolve o banco de teste. No CI ele é obrigatório; fora dele, o teste é pulado.
func URL(t *testing.T) string {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		if os.Getenv("CI") != "" {
			t.Fatal("TEST_DATABASE_URL não definida no CI")
		}
		t.Skip("sem TEST_DATABASE_URL: teste de banco roda no CI")
	}
	return url
}

// Pool devolve um pool já migrado, fechado no fim do teste.
func Pool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := URL(t)
	migrarUmaVez.Do(func() { errMigrar = migrations.Aplicar(context.Background(), url) })
	if errMigrar != nil {
		t.Fatalf("aplicar migrations: %v", errMigrar)
	}
	pool, err := pgxpool.New(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}
