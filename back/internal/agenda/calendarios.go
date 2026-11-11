package agenda

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agenda/google"
	"github.com/Crud-Make/nm2/back/internal/agenda/internal/db"
)

// ListarCalendarios lê os calendários da conta conectada, para o admin escolher.
func (m *Modulo) ListarCalendarios(ctx context.Context, tenant pgtype.UUID) ([]google.Calendario, error) {
	ctx, cancelar := context.WithTimeout(ctx, prazoGoogle)
	defer cancelar()
	con, err := m.abrir(ctx, tenant)
	if err != nil {
		return nil, err
	}
	itens, err := con.cal.Calendarios(ctx)
	if err != nil {
		return nil, m.tratar(ctx, tenant, fmt.Errorf("listar calendários: %w", err))
	}
	return itens, nil
}

// EscolherCalendario grava o calendário do escritório; o id precisa existir na conta (o nome vem de lá).
func (m *Modulo) EscolherCalendario(ctx context.Context, tenant pgtype.UUID, id string) error {
	itens, err := m.ListarCalendarios(ctx, tenant)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(itens, func(c google.Calendario) bool { return c.ID == id })
	if i < 0 {
		return ErrCalendario
	}
	n, err := db.New(m.pool).EscolherCalendario(ctx, db.EscolherCalendarioParams{TenantID: tenant, CalendarioID: id, CalendarioNome: itens[i].Nome})
	if err != nil {
		return fmt.Errorf("escolher calendário: %w", err)
	}
	if n == 0 {
		return ErrNaoConectada
	}
	return nil
}
