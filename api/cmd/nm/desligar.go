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

// desligar para de aceitar requisições e espera as em andamento (20 s) e os jobs já pegos (90 s);
// job que passa disso é cancelado e volta para a fila na hora, em vez de esperar o resgate do River.
func desligar(srv *http.Server, fila *river.Client[pgx.Tx]) error {
	ctx, cancelar := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancelar()
	var errs []error
	if err := srv.Shutdown(ctx); err != nil {
		errs = append(errs, fmt.Errorf("desligar servidor: %w", err))
	}
	// A fila para mesmo se o servidor falhou ao desligar, para nenhum job ficar sem dono.
	if err := pararFila(fila); err != nil {
		errs = append(errs, fmt.Errorf("parar fila: %w", err))
	}
	slog.InfoContext(ctx, "servidor desligado")
	return errors.Join(errs...)
}

func pararFila(fila *river.Client[pgx.Tx]) error {
	ctx, cancelar := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancelar()
	if err := fila.Stop(ctx); err == nil {
		return nil
	}
	ctx2, cancelar2 := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelar2()
	return fila.StopAndCancel(ctx2)
}
