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
	provedor, err := goose.NewProvider(goose.DialectPostgres, db, arquivos, goose.WithSessionLocker(trava))
	if err != nil {
		return fmt.Errorf("preparar migrations: %w", err)
	}
	if _, err := provedor.Up(ctx); err != nil {
		return fmt.Errorf("aplicar migrations: %w", err)
	}

	fila, err := rivermigrate.New(riverpgxv5.New(pool), nil)
	if err != nil {
		return fmt.Errorf("preparar migrations da fila: %w", err)
	}
	if _, err := fila.Migrate(ctx, rivermigrate.DirectionUp, nil); err != nil {
		return fmt.Errorf("aplicar migrations da fila: %w", err)
	}
	return nil
}
