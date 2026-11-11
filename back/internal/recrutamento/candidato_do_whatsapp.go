package recrutamento

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/recrutamento/internal/db"
)

// DoContato é o candidato que é o contato de uma conversa, e a entrevista mais recente dele (zero se não há).
type DoContato struct {
	CandidatoID, EntrevistaID pgtype.UUID
}

// CandidatoDoWhatsapp acha o candidato pelo WhatsApp do contato: o agente do atendimento só age sobre quem fala com ele.
// Número inválido ou sem candidato dá ErrNaoEncontrado.
func (s *Servico) CandidatoDoWhatsapp(ctx context.Context, tenant pgtype.UUID, whatsapp string) (DoContato, error) {
	tel, err := normalizarWhatsapp(whatsapp)
	if err != nil {
		return DoContato{}, ErrNaoEncontrado
	}
	c, err := s.q.AcharCandidatoPorWhatsapp(ctx, db.AcharCandidatoPorWhatsappParams{TenantID: tenant, WhatsappE164: tel})
	if errors.Is(err, pgx.ErrNoRows) {
		return DoContato{}, ErrNaoEncontrado
	}
	if err != nil {
		return DoContato{}, fmt.Errorf("achar candidato pelo whatsapp: %w", err)
	}
	es, err := s.q.ListarEntrevistasCandidato(ctx, db.ListarEntrevistasCandidatoParams{TenantID: tenant, CandidatoID: c.ID})
	if err != nil {
		return DoContato{}, fmt.Errorf("entrevistas do candidato: %w", err)
	}
	d := DoContato{CandidatoID: c.ID}
	if len(es) > 0 {
		d.EntrevistaID = es[0].ID
	}
	return d, nil
}
