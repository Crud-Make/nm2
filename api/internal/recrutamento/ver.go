package recrutamento

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/recrutamento/internal/db"
)

// Ver devolve o candidato com a sugestão da IA; outro tenant dá ErrNaoEncontrado.
func (s *Servico) Ver(ctx context.Context, tenant, id pgtype.UUID) (Detalhe, error) {
	c, err := s.q.AcharCandidato(ctx, db.AcharCandidatoParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return Detalhe{}, ErrNaoEncontrado
	}
	if err != nil {
		return Detalhe{}, fmt.Errorf("achar candidato: %w", err)
	}
	a, err := s.q.AcharAssinatura(ctx, db.AcharAssinaturaParams{TenantID: tenant, CandidatoID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return paraDetalhe(c, nil), nil
	}
	if err != nil {
		return Detalhe{}, fmt.Errorf("achar assinatura: %w", err)
	}
	return paraDetalhe(c, &a), nil
}
