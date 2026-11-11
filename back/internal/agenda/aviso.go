package agenda

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agenda/internal/db"
	"github.com/Crud-Make/nm2/back/internal/aviso"
)

// desconectar marca a agenda revogada e abre o aviso crítico na mesma transação (spec 013, item 16).
// Uma agenda por escritório: o aviso não leva ref_id.
func (m *Modulo) desconectar(ctx context.Context, tenant pgtype.UUID) error {
	return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		n, err := db.New(tx).DesconectarAgenda(ctx, tenant)
		if err != nil || n == 0 {
			return err
		}
		err = aviso.Abrir(ctx, tx, aviso.Novo{
			TenantID: tenant, Tipo: aviso.AgendaDesconectada, Gravidade: aviso.Critico,
			Titulo: "Agenda Google desconectada", Corpo: "O Google recusou o acesso. Conecte a agenda de novo.",
			RefTipo: "agenda",
		})
		if err != nil {
			return fmt.Errorf("aviso da agenda desconectada: %w", err)
		}
		return nil
	})
}

// gravarConexao grava o token novo e fecha o aviso de agenda desconectada na mesma transação.
func (m *Modulo) gravarConexao(ctx context.Context, p db.ConectarAgendaParams) error {
	return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		if err := db.New(tx).ConectarAgenda(ctx, p); err != nil {
			return fmt.Errorf("gravar agenda: %w", err)
		}
		if err := aviso.Resolver(ctx, tx, p.TenantID, aviso.AgendaDesconectada, pgtype.UUID{}); err != nil {
			return fmt.Errorf("resolver aviso da agenda: %w", err)
		}
		return nil
	})
}
