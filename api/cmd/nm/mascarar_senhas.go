package main

import (
	"context"
	"log/slog"

	"github.com/Crud-Make/nm2/api/internal/plataforma/banco"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
)

// mascararSenhas passa a máscara de agora nos trechos já indexados e refaz o embedding dos que mudaram. É para rodar
// depois do deploy que melhora a máscara: PDF, foto e áudio não são relidos. O texto nunca vai ao log, só a contagem.
func mascararSenhas(ctx context.Context, cfg config.Config) error {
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
	n, err := m.base.MascararSenhasExistentes(ctx)
	slog.InfoContext(ctx, "mascarar_senhas.fim", "mudaram", n)
	return err
}
