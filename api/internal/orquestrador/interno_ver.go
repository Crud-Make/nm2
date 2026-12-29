package orquestrador

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

var (
	// ErrPropostaFechada vira 409: a proposta foi recusada, expirou ou já tem outra decisão.
	ErrPropostaFechada = errors.New("proposta do agente fechada")
	// ErrCacoSuspenso vira 409: a administração suspendeu o Caco no tenant (spec 092).
	ErrCacoSuspenso = errors.New("caco suspenso")
	// ErrFaltaDado vira 422: ainda falta o que o cartão pede.
	ErrFaltaDado = errors.New("falta dado para criar a tarefa")
)

// Responsavel é a pessoa do cartão (schema Responsavel do contrato).
type Responsavel struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

// VerProposta devolve a proposta só a quem pediu; outro usuário ou escritório recebe ErrNaoEncontrada (404).
func (n *Interno) VerProposta(ctx context.Context, quem sessao.Identidade, id pgtype.UUID) (PropostaInterna, error) {
	p, err := buscarInterna(ctx, db.New(n.pool), quem, id)
	if err != nil {
		return PropostaInterna{}, err
	}
	return n.paraJSONInterna(ctx, p)
}

func buscarInterna(ctx context.Context, q *db.Queries, quem sessao.Identidade, id pgtype.UUID) (db.PropostasAgenteInterno, error) {
	p, err := q.BuscarPropostaInterna(ctx, db.BuscarPropostaInternaParams{TenantID: quem.TenantID, ID: id,
		UsuarioID: quem.UsuarioID})
	if errors.Is(err, pgx.ErrNoRows) {
		return db.PropostasAgenteInterno{}, ErrNaoEncontrada
	}
	if err != nil {
		return db.PropostasAgenteInterno{}, fmt.Errorf("buscar proposta do agente interno: %w", err)
	}
	return p, nil
}
