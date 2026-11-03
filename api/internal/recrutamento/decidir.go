package recrutamento

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/recrutamento/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

// DecidirAssinatura é a pessoa aceitando ou recusando; só sai de pendente (cenário 5).
func (s *Servico) DecidirAssinatura(ctx context.Context, quem sessao.Identidade, id pgtype.UUID, decisao string) (Detalhe, error) {
	if decisao != "aceita" && decisao != "recusada" {
		return Detalhe{}, ErrInvalido
	}
	if _, err := s.Ver(ctx, quem.TenantID, id); err != nil {
		return Detalhe{}, err
	}
	_, err := s.q.DecidirAssinatura(ctx, db.DecidirAssinaturaParams{Decisao: decisao, DecididoPor: quem.UsuarioID, TenantID: quem.TenantID, CandidatoID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return Detalhe{}, ErrConflito
	}
	if err != nil {
		return Detalhe{}, fmt.Errorf("decidir assinatura: %w", err)
	}
	return s.Ver(ctx, quem.TenantID, id)
}

// DecidirCandidato aprova ou rejeita quem ainda não foi decidido; o UPDATE condicional barra a corrida.
func (s *Servico) DecidirCandidato(ctx context.Context, quem sessao.Identidade, id pgtype.UUID, decisao string) (Detalhe, error) {
	if decisao != "aprovado" && decisao != "rejeitado" {
		return Detalhe{}, ErrInvalido
	}
	atual, err := s.Ver(ctx, quem.TenantID, id)
	if err != nil {
		return Detalhe{}, err
	}
	if atual.Status == "aprovado" || atual.Status == "rejeitado" {
		return Detalhe{}, ErrConflito
	}
	_, err = s.q.MudarStatusCandidato(ctx, db.MudarStatusCandidatoParams{Novo: decisao, DecididoPor: quem.UsuarioID, TenantID: quem.TenantID, ID: id, Esperado: atual.Status})
	if errors.Is(err, pgx.ErrNoRows) {
		return Detalhe{}, ErrConflito
	}
	if err != nil {
		return Detalhe{}, fmt.Errorf("mudar status: %w", err)
	}
	return s.Ver(ctx, quem.TenantID, id)
}
