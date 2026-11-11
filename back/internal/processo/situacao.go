package processo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/processo/internal/db"
)

// SituacaoEmail é o cartão do Outlook em Conexões. Endereco vazio = nenhuma caixa ligada.
type SituacaoEmail struct {
	Endereco string
	UltimaEm time.Time // último e-mail que virou movimentação; zero se nenhum
}

// SituacaoEmail lê a caixa ligada do escritório, sem o token.
func (m *Modulo) SituacaoEmail(ctx context.Context, tenantID pgtype.UUID) (SituacaoEmail, error) {
	r, err := db.New(m.pool).SituacaoEmail(ctx, db.SituacaoEmailParams{TenantID: tenantID, Provedor: provedor})
	if errors.Is(err, pgx.ErrNoRows) {
		return SituacaoEmail{}, nil
	}
	if err != nil {
		return SituacaoEmail{}, fmt.Errorf("situação do e-mail: %w", err)
	}
	return SituacaoEmail{Endereco: r.Endereco, UltimaEm: r.UltimaEm.Time}, nil
}
