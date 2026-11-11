package contato

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/contato/internal/db"
)

// PreencherNomeSeVazio grava o nome que o cliente disse na conversa só quando a ficha ainda não tem nome
// (spec 018, cenário 22); devolve se gravou. Nome que alguém já pôs nunca é trocado.
func PreencherNomeSeVazio(ctx context.Context, b Banco, tenantID, contatoID pgtype.UUID, nome string) (bool, error) {
	n, err := db.New(b).PreencherNomeSeVazio(ctx, db.PreencherNomeSeVazioParams{TenantID: tenantID, ID: contatoID, Nome: nome})
	if err != nil {
		return false, fmt.Errorf("preencher nome do contato: %w", err)
	}
	return n > 0, nil
}
