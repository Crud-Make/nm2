package main

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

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
	rows, err := pool.Query(ctx, `SELECT tenant_id, id FROM clientes WHERE arquivado_em IS NULL ORDER BY tenant_id, criado_em`)
	if err != nil {
		return fmt.Errorf("listar pastas: %w", err)
	}
	pastas, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) ([2]pgtype.UUID, error) {
		var p [2]pgtype.UUID
		return p, r.Scan(&p[0], &p[1])
	})
	if err != nil {
		return fmt.Errorf("listar pastas: %w", err)
	}
	var total int64
	for _, p := range pastas {
		n, err := controladoria.VincularImportados(ctx, pool, p[0], p[1], controladoria.Autor{Caco: true})
		if err != nil {
			return err
		}
		total += n
	}
	slog.InfoContext(ctx, "vincular_importados", "pastas", len(pastas), "vinculados", total)
	return nil
}
