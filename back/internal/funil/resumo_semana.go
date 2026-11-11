package funil

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/funil/internal/db"
)

// Resumo é o bloco "Funil" do relatório da semana (spec 039, item 5).
type Resumo struct {
	Fecharam      int64 `json:"fecharam"`
	FecharamAntes int64 `json:"fecharamAntes"`
	EmAndamento   int64 `json:"emAndamento"`
	ParadosNoTopo int64 `json:"paradosNoTopo"`
}

// ResumoDaSemana conta quem entrou em fechamento em [inicio, fim) e na semana anterior, mais o retrato de agora.
func ResumoDaSemana(ctx context.Context, b Banco, tenant pgtype.UUID, inicio, fim time.Time) (Resumo, error) {
	l, err := db.New(b).ResumoDaSemana(ctx, db.ResumoDaSemanaParams{
		TenantID:    tenant,
		Inicio:      pgtype.Timestamptz{Time: inicio, Valid: true},
		Fim:         pgtype.Timestamptz{Time: fim, Valid: true},
		InicioAntes: pgtype.Timestamptz{Time: inicio.AddDate(0, 0, -7), Valid: true},
	})
	if err != nil {
		return Resumo{}, fmt.Errorf("resumo do funil: %w", err)
	}
	return Resumo{Fecharam: l.Fecharam, FecharamAntes: l.FecharamAntes, EmAndamento: l.EmAndamento, ParadosNoTopo: l.ParadosNoTopo}, nil
}
