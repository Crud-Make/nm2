// Package migrations aplica as migrations (goose, só para frente) e as da fila, antes do deploy.
package migrations

import (
	"context"
	"embed"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
)

//go:embed *.sql
var arquivos embed.FS

// Aplicar usa lock para impedir duas execuções juntas; o lock_timeout desiste em vez de travar tabela em uso.
func Aplicar(ctx context.Context, url string) (err error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return fmt.Errorf("ler DATABASE_URL: %w", err)
	}
	cfg.ConnConfig.RuntimeParams["lock_timeout"] = "5s"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return fmt.Errorf("abrir pool das migrations: %w", err)
	}
	defer pool.Close()

	db := stdlib.OpenDBFromPool(pool)
	defer func() { err = errors.Join(err, db.Close()) }()

	trava, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return fmt.Errorf("criar lock das migrations: %w", err)
	}
	provedor, err := goose.NewProvider(goose.DialectPostgres, db, arquivos,
		goose.WithSessionLocker(trava),
		// Branches paralelos mesclam migrations com número abaixo da última aplicada
		// (ex.: 0077-0079 depois da 0081); sem isto o deploy para (VPS, 01/11/2026).
		goose.WithAllowOutofOrder(true),
	)
	if err != nil {
		return fmt.Errorf("preparar migrations: %w", err)
	}
	if _, err := provedor.Up(ctx); err != nil {
		return fmt.Errorf("aplicar migrations: %w", err)
	}

	return aplicarFila(ctx, pool)
}

// travaFila é a chave do advisory lock das migrations do River, que não trazem lock próprio.
const travaFila = 7_284_510_031

// aplicarFila segura o lock numa conexão própria enquanto o River migra, cada versão na sua transação
// (uma versão só não cabe numa transação: ela acrescenta valor ao enum e já o usa).
func aplicarFila(ctx context.Context, pool *pgxpool.Pool) (err error) {
	fila, err := rivermigrate.New(riverpgxv5.New(pool), nil)
	if err != nil {
		return fmt.Errorf("preparar migrations da fila: %w", err)
	}
	conexao, err := pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("separar conexão do lock da fila: %w", err)
	}
	defer conexao.Release()

	if _, err := conexao.Exec(ctx, "SELECT pg_advisory_lock($1)", travaFila); err != nil {
		return fmt.Errorf("travar migrations da fila: %w", err)
	}
	defer func() {
		_, errSoltar := conexao.Exec(context.WithoutCancel(ctx), "SELECT pg_advisory_unlock($1)", travaFila)
		err = errors.Join(err, errSoltar)
	}()

	if _, err := fila.Migrate(ctx, rivermigrate.DirectionUp, nil); err != nil {
		return fmt.Errorf("aplicar migrations da fila: %w", err)
	}
	return nil
}
