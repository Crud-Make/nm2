package minutas

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
)

// CriarTese grava a tese do escritório em nome de quem pede.
func (m *Modulo) CriarTese(ctx context.Context, q QuemPrompt, e EntradaTese) (TeseMinuta, error) {
	if err := m.validaTese(ctx, q.TenantID, &e); err != nil {
		return TeseMinuta{}, err
	}
	r, err := db.New(m.pool).CriarTeseMinuta(ctx, db.CriarTeseMinutaParams{
		TenantID: q.TenantID, Titulo: e.Titulo, Area: e.Area, Texto: e.Texto, Fundamentos: e.Fundamentos, CriadoPor: q.UsuarioID,
	})
	if err != nil {
		return TeseMinuta{}, fmt.Errorf("criar tese: %w", err)
	}
	slog.InfoContext(ctx, "tese.criada", "tenant_id", q.TenantID.String(), "tese_id", r.ID.String())
	return teseDeDB(q, db.ListarTesesMinutaRow(r)), nil
}

// EditarTese troca título, área, texto e fundamentos (o autor, ou o gestor).
func (m *Modulo) EditarTese(ctx context.Context, q QuemPrompt, id pgtype.UUID, e EntradaTese) (TeseMinuta, error) {
	if err := m.validaTese(ctx, q.TenantID, &e); err != nil {
		return TeseMinuta{}, err
	}
	var r db.EditarTeseMinutaRow
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		qs := db.New(tx)
		if err := teseParaMexer(ctx, qs, q, id); err != nil {
			return err
		}
		var err error
		r, err = qs.EditarTeseMinuta(ctx, db.EditarTeseMinutaParams{
			Titulo: e.Titulo, Area: e.Area, Texto: e.Texto, Fundamentos: e.Fundamentos, TenantID: q.TenantID, ID: id,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrTeseNaoEncontrada
		}
		if err != nil {
			return fmt.Errorf("editar tese: %w", err)
		}
		return nil
	})
	if err != nil {
		return TeseMinuta{}, err
	}
	return teseDeDB(q, db.ListarTesesMinutaRow(r)), nil
}

// ApagarTese apaga a tese (o autor, ou o gestor); repetir dá 404.
func (m *Modulo) ApagarTese(ctx context.Context, q QuemPrompt, id pgtype.UUID) error {
	return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		qs := db.New(tx)
		if err := teseParaMexer(ctx, qs, q, id); err != nil {
			return err
		}
		n, err := qs.ApagarTeseMinuta(ctx, db.ApagarTeseMinutaParams{TenantID: q.TenantID, ID: id})
		if err != nil {
			return fmt.Errorf("apagar tese: %w", err)
		}
		if n == 0 {
			return ErrTeseNaoEncontrada
		}
		slog.InfoContext(ctx, "tese.apagada", "tenant_id", q.TenantID.String(), "tese_id", id.String())
		return nil
	})
}
