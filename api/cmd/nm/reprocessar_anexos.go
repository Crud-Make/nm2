package main

import (
	"context"

	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/plataforma/banco"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
)

// reprocessarAnexos monta os módulos do subcomando reprocessar-anexos e chama o chat.
func reprocessarAnexos(ctx context.Context, cfg config.Config, de, ate string) error {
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
	return chat.ReprocessarAnexos(ctx, pool, e.midias, montarOuvido(cfg, pool, m, e.midias), de, ate)
}
