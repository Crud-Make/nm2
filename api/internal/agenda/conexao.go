package agenda

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agenda/google"
	"github.com/Crud-Make/nm2/api/internal/agenda/internal/db"
)

// conexao é a agenda do escritório já aberta no Google, com o calendário escolhido.
type conexao struct {
	cal          Calendario
	calendarioID string
}

// abrir lê a agenda gravada, decifra o token (tenant como dado associado) e abre o Google.
// Sem agenda ou desconectada: ErrNaoConectada. O contexto precisa viver enquanto a conexão for usada.
func (m *Modulo) abrir(ctx context.Context, tenant pgtype.UUID) (conexao, error) {
	ag, err := db.New(m.pool).BuscarAgenda(ctx, tenant)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && ag.Status != statusAtiva) {
		return conexao{}, ErrNaoConectada
	}
	if err != nil {
		return conexao{}, fmt.Errorf("buscar agenda: %w", err)
	}
	token, err := m.cifra.Decifrar(ag.TokenCifrado, tenant.Bytes[:])
	if err != nil {
		return conexao{}, fmt.Errorf("decifrar token da agenda: %w", err)
	}
	cal, err := m.google.Agenda(ctx, token)
	if err != nil {
		return conexao{}, fmt.Errorf("abrir agenda: %w", err)
	}
	return conexao{cal: cal, calendarioID: ag.CalendarioID}, nil
}

// tratar traduz o erro do Google: autorização revogada desconecta a agenda (cenário 4), fora do ar vira ErrGoogleFora.
func (m *Modulo) tratar(ctx context.Context, tenant pgtype.UUID, err error) error {
	switch {
	case errors.Is(err, google.ErrRevogado):
		if _, e := db.New(m.pool).DesconectarAgenda(ctx, tenant); e != nil {
			slog.ErrorContext(ctx, "agenda: desconectar", "erro", e)
		}
		return ErrNaoConectada
	case errors.Is(err, google.ErrIndisponivel):
		return ErrGoogleFora
	default:
		return err
	}
}

// Estado é o que a tela do admin mostra.
type Estado struct {
	Status         string
	CalendarioID   string
	CalendarioNome string
}

// VerAgenda diz se a agenda está conectada e qual calendário vale.
func (m *Modulo) VerAgenda(ctx context.Context, tenant pgtype.UUID) (Estado, error) {
	ag, err := db.New(m.pool).BuscarAgenda(ctx, tenant)
	if errors.Is(err, pgx.ErrNoRows) {
		return Estado{Status: "nao_conectada"}, nil
	}
	if err != nil {
		return Estado{}, fmt.Errorf("buscar agenda: %w", err)
	}
	if ag.Status != statusAtiva {
		return Estado{Status: ag.Status}, nil
	}
	return Estado{Status: ag.Status, CalendarioID: ag.CalendarioID, CalendarioNome: ag.CalendarioNome}, nil
}
