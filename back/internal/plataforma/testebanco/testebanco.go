// Package testebanco dá aos testes um Postgres migrado; cada teste cria e confere só os próprios dados.
package testebanco

import (
	"context"
	"os"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/banco/migrations"
)

var (
	migrarUmaVez sync.Once
	errMigrar    error
)

// URL é obrigatória no CI; fora dele, o teste de banco é pulado.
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

// Pool migra uma vez por processo e fecha o pool no fim do teste, para nenhum teste vazar conexão.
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
