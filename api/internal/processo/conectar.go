package processo

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/microsoft"
	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// Conectar grava a caixa do escritório; reconectar a mesma caixa só troca o token.
func (m *Modulo) Conectar(ctx context.Context, tenantID pgtype.UUID, endereco string, tok microsoft.Token) error {
	return m.salvarToken(ctx, tenantID, endereco, tok)
}

func (m *Modulo) salvarToken(ctx context.Context, tenantID pgtype.UUID, endereco string, tok microsoft.Token) error {
	claro, err := json.Marshal(tok)
	if err != nil {
		return fmt.Errorf("serializar token: %w", err)
	}
	cifrado, err := m.cifra.Cifrar(claro)
	if err != nil {
		return err
	}
	err = db.New(m.pool).SalvarContaEmail(ctx, db.SalvarContaEmailParams{
		TenantID: tenantID, Provedor: provedor, Endereco: endereco, TokenCifrado: cifrado,
	})
	if err != nil {
		return fmt.Errorf("salvar conta de e-mail: %w", err)
	}
	return nil
}

func (m *Modulo) lerToken(cifrado []byte) (microsoft.Token, error) {
	claro, err := m.cifra.Decifrar(cifrado)
	if err != nil {
		return microsoft.Token{}, err
	}
	var tok microsoft.Token
	if err := json.Unmarshal(claro, &tok); err != nil {
		return microsoft.Token{}, fmt.Errorf("ler token: %w", err)
	}
	return tok, nil
}
