package main

import (
	"context"
	"log/slog"

	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/banco"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
)

// vincularImportados roda, uma vez, o vínculo de importados (PR #599) em todas as pastas ativas de todos os tenants.
func vincularImportados(ctx context.Context, cfg config.Config) error {
	pool, err := banco.Abrir(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	pastas, total, err := controladoria.VincularImportadosDeTodas(ctx, pool)
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "vincular_importados", "pastas", pastas, "vinculados", total)
	return nil
}
