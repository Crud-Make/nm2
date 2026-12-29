package agente

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/conversa"
)

// ConsultasAguardandoEquipe devolve todas as consultas que esperam resposta da equipe (spec 110), a mais antiga primeiro.
func ConsultasAguardandoEquipe(ctx context.Context, b DBTX, tenant pgtype.UUID) ([]conversa.Espera, error) {
	linhas, err := db.New(b).ConsultasAguardandoEquipe(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("consultas aguardando a equipe: %w", err)
	}
	out := make([]conversa.Espera, len(linhas))
	for i, l := range linhas {
		out[i] = conversa.Espera{ConversaID: l.ConversaID, Contato: l.Contato, Responsavel: l.AssumidaPor, Quando: l.AguardandoDesde.Time}
	}
	return out, nil
}

// RetornosVivosAte devolve os retornos prometidos ainda não feitos com hora antes de ate (spec 110), o mais cedo primeiro.
func RetornosVivosAte(ctx context.Context, b DBTX, tenant pgtype.UUID, ate time.Time) ([]conversa.Espera, error) {
	linhas, err := db.New(b).RetornosVivosAte(ctx, db.RetornosVivosAteParams{TenantID: tenant, Ate: pgtype.Timestamptz{Time: ate, Valid: true}})
	if err != nil {
		return nil, fmt.Errorf("retornos vivos: %w", err)
	}
	out := make([]conversa.Espera, len(linhas))
	for i, l := range linhas {
		out[i] = conversa.Espera{ConversaID: l.ConversaID, Contato: l.Contato, Responsavel: l.ResponsavelID, Quando: l.ParaQuando.Time}
	}
	return out, nil
}
