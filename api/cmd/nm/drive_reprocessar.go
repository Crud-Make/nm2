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

// driveReprocessar reimporta os arquivos do Drive pulados pelo importador (sem fonte_id), gravando nome e motivo dos que
// ainda ficarem fora (16/12/2026). Uso único: o servidor no ar indexa as fontes novas.
func driveReprocessar(ctx context.Context, cfg config.Config) error {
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
	fila, err := river.NewClient[pgx.Tx](riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		return fmt.Errorf("cliente da fila: %w", err)
	}
	m.base.LigarFila(fila)
	d, err := moduloDrive(cfg, pool, m.base)
	if err != nil {
		return err
	}
	n, err := d.Reprocessar(ctx)
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "drive_reprocessar.fim", "entraram", n.Entraram, "pulados", n.Pulados, "sumiram", n.Sumiram)
	return nil
}
