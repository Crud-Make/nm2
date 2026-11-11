package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"net/http"
)

// desligar para de aceitar requisições e espera as em andamento e os jobs já pegos, até 20 s.
func desligar(srv *http.Server, fila *river.Client[pgx.Tx]) error {
	ctx, cancelar := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancelar()
	var errs []error
	if err := srv.Shutdown(ctx); err != nil {
		errs = append(errs, fmt.Errorf("desligar servidor: %w", err))
	}
	// A fila para mesmo se o servidor falhou ao desligar, para nenhum job ficar sem dono.
	if err := fila.Stop(ctx); err != nil {
		errs = append(errs, fmt.Errorf("parar fila: %w", err))
	}
	slog.InfoContext(ctx, "servidor desligado")
	return errors.Join(errs...)
}
