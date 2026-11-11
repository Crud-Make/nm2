package contato

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/contato/internal/db"
)

// Ficha é o que a minuta usa do contato (o nome, que a anonimização tira antes da IA) e o canal, por onde o aviso de
// movimentação abre a conversa (spec 026, cenário 31).
type Ficha struct {
	Nome  string
	Canal string
}

// LerFicha lê a ficha do contato; de outro tenant dá ErrNaoEncontrado.
func LerFicha(ctx context.Context, b Banco, tenantID, contatoID pgtype.UUID) (Ficha, error) {
	f, err := db.New(b).Ficha(ctx, db.FichaParams{TenantID: tenantID, ID: contatoID})
	if errors.Is(err, pgx.ErrNoRows) {
		return Ficha{}, ErrNaoEncontrado
	}
	if err != nil {
		return Ficha{}, fmt.Errorf("ler ficha: %w", err)
	}
	return Ficha{Nome: f.Nome, Canal: f.Canal}, nil
}
