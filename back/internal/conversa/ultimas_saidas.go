package conversa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
)

// UltimasSaidas traz o texto das últimas 20 mensagens de texto enviadas, para o veto de repetição (spec 018, cenário 19).
func UltimasSaidas(ctx context.Context, b Banco, tenant, conversa pgtype.UUID) ([]string, error) {
	conteudos, err := db.New(b).UltimasSaidas(ctx, db.UltimasSaidasParams{TenantID: tenant, ConversaID: conversa})
	if err != nil {
		return nil, fmt.Errorf("últimas saídas: %w", err)
	}
	textos := make([]string, 0, len(conteudos))
	for _, c := range conteudos {
		textos = append(textos, textoDe(c))
	}
	return textos, nil
}
