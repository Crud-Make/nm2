// Comando nm é o binário único do NM 2.0: nm servidor | nm migrar.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/instagram"
	"github.com/Crud-Make/nm2/api/internal/plataforma/banco"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/meta"
	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/whatsapp"
	"github.com/Crud-Make/nm2/api/migrations"
)

// versao vem do build: -ldflags "-X main.versao=<commit>".
var versao = "dev"

const uso = "uso: nm servidor | nm migrar"

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := executar(os.Args[1:]); err != nil {
		slog.Error("nm parou com erro", "erro", err)
		os.Exit(1)
	}
}

func executar(args []string) error {
	if len(args) != 1 {
		return errors.New(uso)
	}
	ctx, parar := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer parar()

	cfg, err := config.Carregar(os.Getenv)
	if err != nil {
		return err
	}
	switch args[0] {
	case "servidor":
		return servir(ctx, cfg)
	case "migrar":
		return migrations.Aplicar(ctx, cfg.DatabaseURL)
	default:
		return fmt.Errorf("comando desconhecido %q: %s", args[0], uso)
	}
}

// servir espera as requisições em andamento no SIGTERM: deploy sem queda.
func servir(ctx context.Context, cfg config.Config) error {
	pool, err := banco.Abrir(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	fila, err := montarFila(pool)
	if err != nil {
		return err
	}
	// Start com contexto que o SIGTERM não cancela: cancelar abortaria os jobs; quem para é o Stop.
	if err := fila.Start(context.WithoutCancel(ctx)); err != nil {
		return fmt.Errorf("iniciar fila: %w", err)
	}
	segredo := []byte(cfg.MetaAppSecret)
	wa := whatsapp.New(pool, fila, segredo)
	ig := instagram.New(pool, fila, segredo, meta.HashToken(cfg.InstagramVerifyToken))

	srv := &http.Server{
		Addr:              cfg.Endereco,
		Handler:           servidor.Novo(pool, versao, append(wa.Rotas(), ig.Rotas()...)...),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	falhou := make(chan error, 1)
	go func() { falhou <- srv.ListenAndServe() }()
	slog.Info("servidor no ar", "endereco", cfg.Endereco, "versao", versao)

	select {
	case err := <-falhou:
		return fmt.Errorf("servidor http: %w", err)
	case <-ctx.Done():
	}

	return desligar(srv, fila)
}

// desligar para de aceitar requisições e espera as em andamento e os jobs já pegos, até 20 s.
func desligar(srv *http.Server, fila *river.Client[pgx.Tx]) error {
	ctx, cancelar := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancelar()
	if err := srv.Shutdown(ctx); err != nil {
		return fmt.Errorf("desligar servidor: %w", err)
	}
	if err := fila.Stop(ctx); err != nil {
		return fmt.Errorf("parar fila: %w", err)
	}
	slog.Info("servidor desligado")
	return nil
}

func montarFila(pool *pgxpool.Pool) (*river.Client[pgx.Tx], error) {
	workers := river.NewWorkers()
	river.AddWorker(workers, whatsapp.NovoProcessador(pool))
	river.AddWorker(workers, instagram.NovoProcessador(pool))
	fila, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Queues:  map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 10}},
		Workers: workers,
	})
	if err != nil {
		return nil, fmt.Errorf("criar fila: %w", err)
	}
	return fila, nil
}
