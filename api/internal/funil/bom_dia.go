package funil

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/funil/internal/db"
)

// Pendencia é um lead que compõe uma situação do Bom dia (spec 093): id do contato, nome e o porquê.
type Pendencia struct {
	ID     pgtype.UUID
	Nome   string
	Motivo string
}

// OportunidadesSemAcompanhamento é a situação 1: total e até 100 leads sem mensagem há mais de 48 h.
func OportunidadesSemAcompanhamento(ctx context.Context, b Banco, tenant pgtype.UUID, agora time.Time) (int64, []Pendencia, error) {
	linhas, err := db.New(b).OportunidadesSemAcompanhamento(ctx, db.OportunidadesSemAcompanhamentoParams{
		TenantID: tenant, Limite: pgtype.Timestamptz{Time: agora.Add(-48 * time.Hour), Valid: true},
	})
	if err != nil {
		return 0, nil, fmt.Errorf("oportunidades sem acompanhamento: %w", err)
	}
	out := make([]Pendencia, len(linhas))
	var total int64
	for i, l := range linhas {
		dias := int(agora.Sub(l.Ultima.Time).Hours() / 24)
		out[i] = Pendencia{ID: l.ID, Nome: l.Nome, Motivo: fmt.Sprintf("%s, sem mensagem há %d dias", l.Etapa, dias)}
		total = l.Total
	}
	return total, out, nil
}

// FechadosSemResponsavel é a situação 2: total e até 100 leads em fechamento sem cliente ou sem advogado.
func FechadosSemResponsavel(ctx context.Context, b Banco, tenant pgtype.UUID) (int64, []Pendencia, error) {
	linhas, err := db.New(b).FechadosSemResponsavel(ctx, tenant)
	if err != nil {
		return 0, nil, fmt.Errorf("fechados sem responsável: %w", err)
	}
	out := make([]Pendencia, len(linhas))
	var total int64
	for i, l := range linhas {
		motivo := "cliente sem advogado responsável"
		if l.SemCliente {
			motivo = "fechado sem cliente cadastrado"
		}
		out[i] = Pendencia{ID: l.ID, Nome: l.Nome, Motivo: motivo}
		total = l.Total
	}
	return total, out, nil
}
