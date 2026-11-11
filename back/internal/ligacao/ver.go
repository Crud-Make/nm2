package ligacao

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/ligacao/internal/db"
)

// Ver devolve a ligação com a transcrição e o parecer; de outro tenant é não encontrada (item 11).
func (s *Servico) Ver(ctx context.Context, tenant, id pgtype.UUID) (Detalhe, error) {
	l, err := s.q.VerLigacao(ctx, db.VerLigacaoParams{ID: id, TenantID: tenant})
	if errors.Is(err, pgx.ErrNoRows) {
		return Detalhe{}, ErrNaoEncontrado
	}
	if err != nil {
		return Detalhe{}, fmt.Errorf("ver ligação: %w", err)
	}
	return visao(l), nil
}

// Audio devolve o áudio decifrado; de outro tenant é não encontrado (item 13).
func (s *Servico) Audio(ctx context.Context, tenant, id pgtype.UUID) (audio []byte, mime string, err error) {
	l, err := s.q.VerLigacao(ctx, db.VerLigacaoParams{ID: id, TenantID: tenant})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", ErrNaoEncontrado
	}
	if err != nil {
		return nil, "", fmt.Errorf("achar ligação: %w", err)
	}
	audio, f, err := s.lerAudio(tenant, l.MidiaID)
	return audio, f.mime, err
}
