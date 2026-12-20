package processo

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// motivosRevisao segue a prioridade da query ProcessosParaRevisao (1, 2, 3).
var motivosRevisao = [...]string{1: "prazo em até 3 dias ou vencido", 2: "movimentação sem ciência ou a conferir", 3: "parado há 30 dias ou mais"}

// ParaRevisao é um processo da situação 4 do Bom dia (spec 093), com o motivo de maior prioridade.
type ParaRevisao struct {
	ID     pgtype.UUID
	Numero string
	Motivo string
}

// ProcessosParaRevisao devolve o total de processos distintos e até 100; hoje é o dia civil de São Paulo.
func ProcessosParaRevisao(ctx context.Context, b Banco, tenant pgtype.UUID, hoje time.Time) (int64, []ParaRevisao, error) {
	linhas, err := db.New(b).ProcessosParaRevisao(ctx, db.ProcessosParaRevisaoParams{
		TenantID: tenant, Hoje: pgtype.Date{Time: hoje, Valid: true},
	})
	if err != nil {
		return 0, nil, fmt.Errorf("processos para revisão: %w", err)
	}
	out := make([]ParaRevisao, len(linhas))
	var total int64
	for i, l := range linhas {
		out[i] = ParaRevisao{ID: l.ID, Numero: l.NumeroCnj, Motivo: motivosRevisao[l.Prioridade]}
		total = l.Total
	}
	return total, out, nil
}
