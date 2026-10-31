package orquestrador

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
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

// fechar muda a proposta aberta com UPDATE condicional, resolve o aviso dela e publica o fato, numa transação.
func (m *Modulo) fechar(ctx context.Context, p db.Proposta, d decisao) (Proposta, error) {
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		nova, err := db.New(tx).DecidirProposta(ctx, db.DecidirPropostaParams{Status: d.status, DecididaPor: d.quem,
			MotivoRecusa: pgtype.Text{String: d.motivo, Valid: d.motivo != ""}, TenantID: p.TenantID, ID: p.ID})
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
