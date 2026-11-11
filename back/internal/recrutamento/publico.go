package recrutamento

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/back/internal/recrutamento/internal/db"
)

// Publico é o CandidatoPublico: só o que a página do candidato mostra.
type Publico struct {
	Nome        string `json:"nome"`
	Vaga        string `json:"vaga"`
	FotoEnviada bool   `json:"fotoEnviada"`
}

// porToken acha o link válido e o candidato dele; vencido, usado, inexistente ou apagado dão o mesmo erro (cenário 4).
func (s *Servico) porToken(ctx context.Context, token string) (db.LinksCandidato, db.Candidato, error) {
	if b, err := base64.RawURLEncoding.DecodeString(token); err != nil || len(b) != 32 {
		return db.LinksCandidato{}, db.Candidato{}, ErrNaoEncontrado // formato errado nem vai ao banco
	}
	l, err := s.q.AcharLinkValido(ctx, hashToken(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return l, db.Candidato{}, ErrNaoEncontrado
	}
	if err != nil {
		return l, db.Candidato{}, fmt.Errorf("achar link: %w", err)
	}
	c, err := s.q.AcharCandidato(ctx, db.AcharCandidatoParams{TenantID: l.TenantID, ID: l.CandidatoID})
	if errors.Is(err, pgx.ErrNoRows) {
		return l, c, ErrNaoEncontrado
	}
	if err != nil {
		return l, c, fmt.Errorf("achar candidato: %w", err)
	}
	return l, c, nil
}

// VerPublico é a página do link.
func (s *Servico) VerPublico(ctx context.Context, token string) (Publico, error) {
	_, c, err := s.porToken(ctx, token)
	if err != nil {
		return Publico{}, err
	}
	return Publico{Nome: c.Nome, Vaga: c.Vaga}, nil
}
