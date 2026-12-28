package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/banco"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
)

// driveImportarPasta importa uma pasta do Drive (link) em cada escritório com Drive conectado que a enxerga, ignorando
// o cursor do importador periódico (16/12/2026: pasta compartilhada que nunca entrava).
func driveImportarPasta(ctx context.Context, cfg config.Config, link string) error {
	id, ok := drive.ExtrairIDPasta(link)
	if !ok {
		return fmt.Errorf("link de pasta do drive inválido: %s", link)
	}
	d, fechar, err := abrirDrive(ctx, cfg)
	if err != nil {
		return err
	}
	defer fechar()
	tenants, err := d.Contas(ctx)
	if err != nil {
		return err
	}
	for _, t := range tenants {
		r, err := d.ImportarPasta(ctx, t, id)
		if errors.Is(err, drive.ErrSemAcesso) {
			slog.WarnContext(ctx, "drive_importar_pasta.sem_acesso", "tenant_id", t.String())
			continue
		}
		if errors.Is(err, drive.ErrForaDasPermitidas) {
			slog.WarnContext(ctx, "drive_importar_pasta.fora_das_permitidas", "tenant_id", t.String())
			continue
		}
		if err != nil {
			return err
		}
		slog.InfoContext(ctx, "drive_importar_pasta.fim", "tenant_id", t.String(), "encontrados", r.Encontrados,
			"importados", r.Importados, "ja_tinha", r.JaTinha, "pulados", r.Pulados, "nao_vieram", r.NaoVieram, "resta", r.Resta,
			"subpastas", r.Subpastas, "por_tipo", r.PorTipo)
	}
	return nil
}

// abrirDrive monta o módulo do Drive com a base ligada à fila, fora do servidor.
func abrirDrive(ctx context.Context, cfg config.Config) (*drive.Modulo, func(), error) {
	pool, err := banco.Abrir(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, nil, err
	}
	falhou := func(err error) (*drive.Modulo, func(), error) { pool.Close(); return nil, nil, err }
	e, err := montarEnvio(cfg, pool)
	if err != nil {
		return falhou(err)
	}
	m, err := montarModulos(cfg, pool, e)
	if err != nil {
		return falhou(err)
	}
	fila, err := river.NewClient[pgx.Tx](riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		return falhou(fmt.Errorf("cliente da fila: %w", err))
	}
	m.base.LigarFila(fila)
	d, err := moduloDrive(cfg, pool, m.base)
	if err != nil {
		return falhou(err)
	}
	return d, pool.Close, nil
}
