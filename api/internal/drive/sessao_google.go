package drive

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/drive/internal/db"
	gdrive "github.com/Crud-Make/nm2/api/internal/plataforma/drive"
)

// sessaoGoogle abre a Drive API com o token cifrado do tenant; ErrDesconectado sem app ou sem conta.
func (m *Modulo) sessaoGoogle(ctx context.Context, tenant pgtype.UUID) (*gdrive.Pasta, error) {
	if m.google == nil {
		return nil, ErrDesconectado
	}
	conta, err := db.New(m.pool).LerConta(ctx, tenant)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrDesconectado
	}
	if err != nil {
		return nil, fmt.Errorf("ler conta do drive: %w", err)
	}
	token, err := m.cifra.Decifrar(conta.TokenCifrado, tenant.Bytes[:])
	if err != nil {
		return nil, fmt.Errorf("decifrar token do drive: %w", err)
	}
	return m.google.Pasta(ctx, token)
}
