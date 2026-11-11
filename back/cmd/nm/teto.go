package main

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente"
	"github.com/Crud-Make/nm2/back/internal/plataforma/banco"
	"github.com/Crud-Make/nm2/back/internal/plataforma/config"
)

// tetoPadrao é a palavra que volta o escritório ao teto da plataforma.
const tetoPadrao = "padrao"

// tetoIA grava o teto mensal da IA de um escritório, ou volta ao padrão (spec 023, cenário 4); sem tela.
func tetoIA(ctx context.Context, cfg config.Config, tenantID, valor string) error {
	var tenant pgtype.UUID
	if err := tenant.Scan(tenantID); err != nil {
		return fmt.Errorf("teto-ia: tenant inválido: %w", err)
	}
	pool, err := banco.Abrir(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if valor == tetoPadrao {
		if err := agente.VoltarTetoAoPadrao(ctx, pool, tenant); err != nil {
			return fmt.Errorf("teto-ia: %w", err)
		}
		slog.InfoContext(ctx, "teto da IA no padrão", "tenant_id", tenantID, "dolares", cfg.IATetoMensalDolares)
		return nil
	}
	dolares, err := strconv.ParseFloat(valor, 64)
	if err != nil {
		return fmt.Errorf("teto-ia: %q não é um valor em dólares nem %q", valor, tetoPadrao)
	}
	if err := agente.DefinirTeto(ctx, pool, tenant, dolares); err != nil {
		return fmt.Errorf("teto-ia: %w", err)
	}
	slog.InfoContext(ctx, "teto da IA definido", "tenant_id", tenantID, "dolares", dolares)
	return nil
}
