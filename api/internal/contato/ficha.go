package contato

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/contato/internal/db"
)

// Ficha é o que a minuta usa do contato; IDExterno é o telefone no WhatsApp.
type Ficha struct {
	Canal     string
	IDExterno string
	Nome      string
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
	return Ficha{Canal: f.Canal, IDExterno: f.IDExterno, Nome: f.Nome}, nil
}
