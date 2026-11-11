package conversa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
)

// ContatosDasConversas devolve o nome do contato de cada conversa do tenant numa consulta só; conversa apagada ou
// de outro tenant não aparece no mapa.
func ContatosDasConversas(ctx context.Context, b Banco, tenant pgtype.UUID, conversas []pgtype.UUID) (map[pgtype.UUID]string, error) {
	if len(conversas) == 0 {
		return map[pgtype.UUID]string{}, nil
	}
	linhas, err := db.New(b).ContatosDasConversas(ctx, db.ContatosDasConversasParams{TenantID: tenant, Ids: conversas})
	if err != nil {
		return nil, fmt.Errorf("contatos das conversas: %w", err)
	}
	nomes := make(map[pgtype.UUID]string, len(linhas))
	for _, l := range linhas {
		nomes[l.ID] = l.Nome
	}
	return nomes, nil
}
