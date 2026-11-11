package agenda

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agenda/google"
	"github.com/Crud-Make/nm2/back/internal/agenda/internal/db"
	"github.com/Crud-Make/nm2/back/internal/captacao/webhook"
)

// Desmarcar apaga o evento no Google e marca a reunião como desmarcada. Repetir devolve o mesmo resultado;
// evento já apagado no Google conta como desmarcado (cenário 13).
func (m *Modulo) Desmarcar(ctx context.Context, tenant, id pgtype.UUID) (db.Reunio, error) {
	r, err := db.New(m.pool).BuscarReuniao(ctx, db.BuscarReuniaoParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return db.Reunio{}, ErrNaoEncontrada
	}
	if err != nil {
		return db.Reunio{}, fmt.Errorf("buscar reunião: %w", err)
	}
	if r.Status != statusMarcou {
		return r, nil
	}
	if err := m.apagarEvento(ctx, tenant, r.EventoGoogleID); err != nil {
		return db.Reunio{}, err
	}
	return m.registrarDesmarcada(ctx, tenant, id)
}

func (m *Modulo) apagarEvento(ctx context.Context, tenant pgtype.UUID, evento string) error {
	ctx, cancelar := context.WithTimeout(ctx, prazoGoogle)
	defer cancelar()
	con, err := m.abrir(ctx, tenant)
	if err != nil {
		return err
	}
	err = con.cal.ApagarEvento(ctx, con.calendarioID, evento)
	if err != nil && !errors.Is(err, google.ErrNaoEncontrado) {
		return m.tratar(ctx, tenant, fmt.Errorf("apagar evento: %w", err))
	}
	return nil
}

// registrarDesmarcada muda o estado e avisa a conversa na mesma transação.
func (m *Modulo) registrarDesmarcada(ctx context.Context, tenant, id pgtype.UUID) (db.Reunio, error) {
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return db.Reunio{}, fmt.Errorf("abrir transação: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }() // depois do commit não faz nada
	q := db.New(tx)
	r, err := q.DesmarcarReuniao(ctx, db.DesmarcarReuniaoParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) { // outra chamada desmarcou junto
		return db.New(m.pool).BuscarReuniao(ctx, db.BuscarReuniaoParams{TenantID: tenant, ID: id})
	}
	if err != nil {
		return db.Reunio{}, fmt.Errorf("desmarcar reunião: %w", err)
	}
	if err := q.AvisarConversa(ctx, db.AvisarConversaParams{TenantID: tenant, ConversaID: r.ConversaID, Tipo: EventoDesmarcada}); err != nil {
		return db.Reunio{}, fmt.Errorf("avisar conversa: %w", err)
	}
	if err := emitirReuniao(ctx, tx, webhook.ReuniaoDesmarcada, r); err != nil {
		return db.Reunio{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return db.Reunio{}, fmt.Errorf("gravar desmarcação: %w", err)
	}
	return r, nil
}
