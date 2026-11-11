package captacao

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/captacao/internal/db"
)

// GerarSegredo troca o segredo da fonte e devolve o texto novo, que ninguém mais vê; o antigo para de valer.
func (m *Modulo) GerarSegredo(ctx context.Context, tenantID, id pgtype.UUID) (string, error) {
	segredo, err := novoSegredoAleatorio()
	if err != nil {
		return "", err
	}
	cifrado, err := m.cifra.Cifrar([]byte(segredo), tenantID.Bytes[:])
	if err != nil {
		return "", fmt.Errorf("cifrar segredo: %w", err)
	}
	if err := m.gravarSegredo(ctx, tenantID, id, cifrado); err != nil {
		return "", err
	}
	return segredo, nil
}

// RemoverSegredo tira a assinatura obrigatória da fonte.
func (m *Modulo) RemoverSegredo(ctx context.Context, tenantID, id pgtype.UUID) error {
	return m.gravarSegredo(ctx, tenantID, id, nil)
}

func (m *Modulo) gravarSegredo(ctx context.Context, tenantID, id pgtype.UUID, cifrado []byte) error {
	n, err := db.New(m.pool).GravarSegredo(ctx, db.GravarSegredoParams{SegredoCifrado: cifrado, TenantID: tenantID, ID: id})
	if err != nil {
		return fmt.Errorf("gravar segredo: %w", err)
	}
	if n == 0 {
		return ErrNaoEncontrada
	}
	return nil
}
