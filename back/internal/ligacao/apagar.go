package ligacao

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/ligacao/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Apagar remove a ligação e o áudio; só o admin ou quem enviou (item 12).
func (s *Servico) Apagar(ctx context.Context, q sessao.Identidade, id pgtype.UUID) error {
	l, err := s.q.VerLigacao(ctx, db.VerLigacaoParams{ID: id, TenantID: q.TenantID})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNaoEncontrado
	}
	if err != nil {
		return fmt.Errorf("achar ligação: %w", err)
	}
	admin := q.Papel == sessao.Admin
	if !admin && l.EnviadoPor != q.UsuarioID {
		return ErrProibido
	}
	a, err := s.q.ApagarLigacao(ctx, db.ApagarLigacaoParams{ID: id, TenantID: q.TenantID, UsuarioID: q.UsuarioID, Admin: admin})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNaoEncontrado // apagada enquanto isso
	}
	if err != nil {
		return fmt.Errorf("apagar ligação: %w", err)
	}
	_ = s.raiz.Remove(caminhoAudio(q.TenantID, a.MidiaID)) // sem a linha, ninguém chega no arquivo
	return nil
}
