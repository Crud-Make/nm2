package orquestrador

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
)

// feitas é equipe.Feitas do pedido: as escritas das ferramentas ficam em caco_ferramentas_feitas com o pedido na chave.
type feitas struct {
	q              *db.Queries
	tenant, pedido pgtype.UUID
}

func (f feitas) Buscar(ctx context.Context, chave string) (json.RawMessage, bool, error) {
	r, err := f.q.BuscarCacoFerramentaFeita(ctx, db.BuscarCacoFerramentaFeitaParams{TenantID: f.tenant, Chave: f.chave(chave)})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("buscar ferramenta feita: %w", err)
	}
	return r, true, nil
}

func (f feitas) Gravar(ctx context.Context, chave string, resultado json.RawMessage) error {
	err := f.q.GravarCacoFerramentaFeita(ctx, db.GravarCacoFerramentaFeitaParams{TenantID: f.tenant, Chave: f.chave(chave), Resultado: resultado})
	if err != nil {
		return fmt.Errorf("gravar ferramenta feita: %w", err)
	}
	return nil
}

func (f feitas) chave(c string) string { return f.pedido.String() + ":" + c }
