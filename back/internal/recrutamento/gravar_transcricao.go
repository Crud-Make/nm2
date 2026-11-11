package recrutamento

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/recrutamento/internal/db"
)

// GravarTranscricao grava o texto da entrevista e passa o candidato a entrevistado (cenários 9 e 12).
// Candidato fora de agendado ou entrevistado é ErrConflito; nada é gravado.
func (s *Servico) GravarTranscricao(ctx context.Context, tenant, id pgtype.UUID, texto string) (Entrevista, error) {
	if strings.TrimSpace(texto) == "" || len(texto) > transcricaoMaxima {
		return Entrevista{}, ErrInvalido
	}
	var e db.Entrevista
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		var err error
		e, err = q.GravarTranscricao(ctx, db.GravarTranscricaoParams{
			Transcricao: pgtype.Text{String: texto, Valid: true}, TenantID: tenant, ID: id,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrado
		}
		if err != nil {
			return err
		}
		_, err = q.MudarStatusCandidatoDe(ctx, db.MudarStatusCandidatoDeParams{
			Novo: "entrevistado", TenantID: tenant, ID: e.CandidatoID, Esperados: []string{"agendado", "entrevistado"},
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrConflito
		}
		return err
	})
	if errors.Is(err, ErrNaoEncontrado) || errors.Is(err, ErrConflito) {
		return Entrevista{}, err
	}
	if err != nil {
		return Entrevista{}, fmt.Errorf("gravar transcrição: %w", err)
	}
	return paraEntrevista(e), nil
}
