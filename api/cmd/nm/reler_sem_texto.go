package main

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/plataforma/banco"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
)

// relerSemTexto põe de novo na fila as fontes sem_texto, falhou e sem_credencial de todos os escritórios, para o PDF escaneado e a foto
// passarem pela leitura por IA (16/12/2026). Uso único: o servidor no ar processa os jobs.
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
	rows, err := pool.Query(ctx, `SELECT tenant_id, id FROM fontes_conhecimento WHERE estado IN ('sem_texto', 'falhou', 'sem_credencial') ORDER BY criada_em`)
	if err != nil {
		return fmt.Errorf("listar sem_texto: %w", err)
	}
	ids, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) ([2]pgtype.UUID, error) {
		var v [2]pgtype.UUID
		return v, r.Scan(&v[0], &v[1])
	})
	if err != nil {
		return fmt.Errorf("listar sem_texto: %w", err)
	}
	for _, v := range ids {
		if _, err := m.base.Reindexar(ctx, v[0], v[1]); err != nil {
			return fmt.Errorf("reindexar %s: %w", v[1].String(), err)
		}
	}
	slog.InfoContext(ctx, "reler_sem_texto.fim", "total", len(ids))
	return nil
}
