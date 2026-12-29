package main

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/plataforma/banco"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
)

// relerSemTexto liga o conhecimento.RelerSemTexto à fila. Uso único: o servidor no ar processa os jobs.
func relerSemTexto(ctx context.Context, cfg config.Config) error {
	pool, err := banco.Abrir(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	e, err := montarEnvio(cfg, pool)
	if err != nil {
		return err
	}
	m, err := montarModulos(cfg, pool, e)
	if err != nil {
		return err
	}
	// Cliente só de inserção (sem filas): quem trabalha é o servidor.
	fila, err := river.NewClient[pgx.Tx](riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		return fmt.Errorf("cliente da fila: %w", err)
	}
	m.base.LigarFila(fila)
	total, err := m.base.RelerSemTexto(ctx)
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "reler_sem_texto.fim", "total", total)
	return nil
}
