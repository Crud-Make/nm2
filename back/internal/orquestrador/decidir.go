package orquestrador

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/orquestrador/internal/db"
)

var (
	// ErrNaoEncontrada vira 404: a proposta não existe neste escritório.
	ErrNaoEncontrada = errors.New("proposta não encontrada")
	// ErrJaDecidida vira 409: outra pessoa decidiu antes (cenário 12).
	ErrJaDecidida = errors.New("proposta já decidida")
)

// decisao é o fechamento de uma proposta; junto roda o que a aprovação faz no banco.
type decisao struct {
	status string
	quem   pgtype.UUID
	motivo string
	junto  func(ctx context.Context, tx pgx.Tx) error
}

// reservar passa a proposta a executando antes da chamada externa; quem perde a reserva recebe 409 sem executar.
func (m *Modulo) reservar(ctx context.Context, p db.Proposta, quem pgtype.UUID) (db.Proposta, error) {
	r, err := db.New(m.pool).ReservarProposta(ctx, db.ReservarPropostaParams{DecididaPor: quem, TenantID: p.TenantID, ID: p.ID})
	if errors.Is(err, pgx.ErrNoRows) {
		return db.Proposta{}, ErrJaDecidida
	}
	if err != nil {
		return db.Proposta{}, fmt.Errorf("reservar proposta: %w", err)
	}
	return r, nil
}

// buscar lê a proposta do tenant com o nome de quem decidiu.
func (m *Modulo) buscar(ctx context.Context, tenant, id pgtype.UUID) (db.Proposta, string, error) {
	r, err := db.New(m.pool).BuscarProposta(ctx, db.BuscarPropostaParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return db.Proposta{}, "", ErrNaoEncontrada
	}
	if err != nil {
		return db.Proposta{}, "", fmt.Errorf("buscar proposta: %w", err)
	}
	return r.Proposta, r.DecididaPorNome, nil
}

// jaDecidida devolve a decisão de quem repete o próprio pedido (idempotência) e 409 para os outros.
func jaDecidida(p db.Proposta, nome string, quem pgtype.UUID, aceitos ...string) (Proposta, error) {
	for _, s := range aceitos {
		if p.Status == s && p.DecididaPor == quem {
			return paraJSON(p, nome), nil
		}
	}
	return Proposta{}, ErrJaDecidida
}

// fechar muda a proposta (aberta, ou executando de quem reservou) com UPDATE condicional, resolve o aviso dela e
// publica o fato, numa transação.
func (m *Modulo) fechar(ctx context.Context, p db.Proposta, d decisao) (Proposta, error) {
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		motivo := pgtype.Text{String: d.motivo, Valid: d.motivo != ""}
		var nova db.Proposta
		var err error
		if p.Status == statusExecutando {
			nova, err = db.New(tx).ConcluirProposta(ctx, db.ConcluirPropostaParams{Status: d.status, MotivoRecusa: motivo,
				TenantID: p.TenantID, ID: p.ID, DecididaPor: d.quem})
		} else {
			nova, err = db.New(tx).DecidirProposta(ctx, db.DecidirPropostaParams{Status: d.status, DecididaPor: d.quem,
				MotivoRecusa: motivo, TenantID: p.TenantID, ID: p.ID})
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrJaDecidida
		}
		if err != nil {
			return fmt.Errorf("decidir proposta: %w", err)
		}
		if err := aviso.Resolver(ctx, tx, p.TenantID, aviso.PropostaDoAgente, p.ID); err != nil {
			return err
		}
		if d.junto != nil {
			if err := d.junto(ctx, tx); err != nil {
				return err
			}
		}
		return publicarDecisao(ctx, tx, nova)
	})
	if err != nil {
		return Proposta{}, err
	}
	p, nome, err := m.buscar(ctx, p.TenantID, p.ID)
	return paraJSON(p, nome), err
}

func publicarDecisao(ctx context.Context, tx pgx.Tx, p db.Proposta) error {
	switch p.Status {
	case statusAprovada:
		return publicar(ctx, tx, p.TenantID, EventoAprovada, p)
	case statusRecusada:
		return publicar(ctx, tx, p.TenantID, EventoRecusada, p)
	}
	return nil
}
