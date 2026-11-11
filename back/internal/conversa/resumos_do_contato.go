package conversa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
)

// ResumosDoContato devolve o resumo de cada conversa do contato que já tem um, a mais recente primeiro (spec 019).
func ResumosDoContato(ctx context.Context, b Banco, tenant, contato pgtype.UUID) ([]string, error) {
	linhas, err := db.New(b).ResumosDoContato(ctx, db.ResumosDoContatoParams{TenantID: tenant, ContatoID: contato})
	if err != nil {
		return nil, fmt.Errorf("resumos do contato: %w", err)
	}
	resumos := make([]string, 0, len(linhas))
	for _, l := range linhas {
		resumos = append(resumos, l.Resumo)
	}
	return resumos, nil
}
