package contato

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/contato/internal/db"
)

// PeloNomeCompleto devolve até dois contatos com o nome igual, sem acento, sem caixa e com espaços únicos (spec 026,
// cenário 29a): dois na volta quer dizer homônimo, e o agente não liga.
func PeloNomeCompleto(ctx context.Context, b Banco, tenantID pgtype.UUID, nome string) ([]pgtype.UUID, error) {
	ls, err := db.New(b).ContatosPeloNome(ctx, db.ContatosPeloNomeParams{TenantID: tenantID, Nome: nome})
	if err != nil {
		return nil, fmt.Errorf("contatos pelo nome: %w", err)
	}
	ids := make([]pgtype.UUID, 0, len(ls))
	for _, l := range ls {
		ids = append(ids, l.ID)
	}
	return ids, nil
}
