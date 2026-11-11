package agenda

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agenda/google"
	"github.com/Crud-Make/nm2/back/internal/agenda/internal/db"
)

// ListarReunioes devolve as reuniões da conversa, a mais recente primeiro. As futuras são relidas no Google
// (cenários 13 e 14): hora mudada vira a hora nova, evento apagado vira desmarcada. Google fora do ar não derruba o card.
func (m *Modulo) ListarReunioes(ctx context.Context, tenant, conversa pgtype.UUID) ([]db.Reunio, error) {
	q := db.New(m.pool)
	if err := m.conversaDoTenant(ctx, q, tenant, conversa); err != nil {
		return nil, err
	}
	itens, err := q.ListarReunioesDaConversa(ctx, db.ListarReunioesDaConversaParams{TenantID: tenant, ConversaID: conversa})
	if err != nil {
		return nil, fmt.Errorf("listar reuniões: %w", err)
	}
	for i, r := range itens {
		if r.Status == statusMarcou && r.Fim.Time.After(m.agora()) {
			itens[i] = m.reler(ctx, tenant, r)
		}
	}
	return itens, nil
}

// reler confere o evento no Google; qualquer falha deixa a reunião como está.
func (m *Modulo) reler(ctx context.Context, tenant pgtype.UUID, r db.Reunio) db.Reunio {
	ctx, cancelar := context.WithTimeout(ctx, prazoGoogle)
	defer cancelar()
	con, err := m.abrir(ctx, tenant)
	if err != nil {
		return r
	}
	ev, err := con.cal.Evento(ctx, con.calendarioID, r.EventoGoogleID)
	if errors.Is(err, google.ErrNaoEncontrado) || (err == nil && ev.Cancelado) {
		if novo, e := m.registrarDesmarcada(ctx, tenant, r.ID); e == nil {
			return novo
		}
		return r
	}
	if err != nil {
		slog.WarnContext(ctx, "agenda: reler evento", "erro", m.tratar(ctx, tenant, err))
		return r
	}
	if ev.Inicio.Equal(r.Inicio.Time) && ev.Fim.Equal(r.Fim.Time) {
		return r
	}
	ini, fim := pgtype.Timestamptz{Time: ev.Inicio, Valid: true}, pgtype.Timestamptz{Time: ev.Fim, Valid: true}
	_, err = db.New(m.pool).AtualizarHorarioReuniao(ctx, db.AtualizarHorarioReuniaoParams{TenantID: tenant, ID: r.ID, Inicio: ini, Fim: fim})
	if err != nil {
		slog.WarnContext(ctx, "agenda: atualizar horário", "erro", err)
		return r
	}
	r.Inicio, r.Fim = ini, fim
	return r
}
