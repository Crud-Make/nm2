package conversa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
)

// ResumoDaConversa é o que o Operador gravou pela conversa (spec 018, cenário 24).
type ResumoDaConversa struct {
	Resumo       string   // vazio enquanto nenhum turno fechou
	Compromissos []string // nunca nil
	Em           time.Time
}

// GravarResumo troca o resumo e os compromissos da conversa; de outro tenant dá ErrNaoEncontrada.
func GravarResumo(ctx context.Context, b Banco, tenant, conversa pgtype.UUID, resumo string, compromissos []string) error {
	bruto, err := json.Marshal(semNil(compromissos))
	if err != nil {
		return fmt.Errorf("compromissos: %w", err)
	}
	n, err := db.New(b).GravarResumo(ctx, db.GravarResumoParams{Resumo: resumo, Compromissos: bruto, TenantID: tenant, ID: conversa})
	if err != nil {
		return fmt.Errorf("gravar resumo: %w", err)
	}
	if n == 0 {
		return ErrNaoEncontrada
	}
	return nil
}

// VerResumo lê o resumo e os compromissos; de outro tenant dá ErrNaoEncontrada.
func VerResumo(ctx context.Context, b Banco, tenant, conversa pgtype.UUID) (ResumoDaConversa, error) {
	l, err := db.New(b).VerResumo(ctx, db.VerResumoParams{TenantID: tenant, ID: conversa})
	if errors.Is(err, pgx.ErrNoRows) {
		return ResumoDaConversa{}, ErrNaoEncontrada
	}
	if err != nil {
		return ResumoDaConversa{}, fmt.Errorf("ver resumo: %w", err)
	}
	compromissos, err := lerCompromissos(l.Compromissos)
	if err != nil {
		return ResumoDaConversa{}, err
	}
	return ResumoDaConversa{Resumo: l.Resumo, Compromissos: compromissos, Em: l.ResumoEm.Time}, nil
}
