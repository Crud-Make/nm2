package migrations

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
)

// bancoDeTeste devolve o Postgres de teste. No CI ele é obrigatório; fora dele, o teste é pulado.
func bancoDeTeste(t *testing.T) string {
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

func TestAplicar_DuasVezesSemErro(t *testing.T) {
	url := bancoDeTeste(t)
	ctx := context.Background()
	for i := range 2 {
		if err := Aplicar(ctx, url); err != nil {
			t.Fatalf("execução %d: %v", i+1, err)
		}
	}

	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }() // fechar no fim do teste é só limpeza

	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // o rollback no fim do teste é só limpeza

	var id string
	if err := tx.QueryRow(ctx, "INSERT INTO tenants (nome) VALUES ('Escritório A') RETURNING id").Scan(&id); err != nil {
		t.Fatalf("inserir tenant: %v", err)
	}
	if id == "" {
		t.Fatal("o id do tenant devia vir do uuidv7()")
	}
}
