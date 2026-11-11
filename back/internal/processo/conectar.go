package processo

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/microsoft"
	"github.com/Crud-Make/nm2/back/internal/processo/internal/db"
)

// Conectar grava a caixa do escritório; reconectar a mesma caixa só troca o token.
func (m *Modulo) Conectar(ctx context.Context, tenantID pgtype.UUID, endereco string, tok microsoft.Token) error {
	cifrado, err := m.cifrarToken(tenantID, tok)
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

// O tenant é o dado associado: token copiado para a linha de outro escritório não decifra.
func (m *Modulo) cifrarToken(tenantID pgtype.UUID, tok microsoft.Token) ([]byte, error) {
	claro, err := json.Marshal(tok)
	if err != nil {
		return nil, fmt.Errorf("serializar token: %w", err)
	}
	return m.cifra.Cifrar(claro, tenantID.Bytes[:])
}

func (m *Modulo) lerToken(tenantID pgtype.UUID, cifrado []byte) (microsoft.Token, error) {
	claro, err := m.cifra.Decifrar(cifrado, tenantID.Bytes[:])
	if err != nil {
		return microsoft.Token{}, err
	}
	var tok microsoft.Token
	if err := json.Unmarshal(claro, &tok); err != nil {
		return microsoft.Token{}, fmt.Errorf("ler token: %w", err)
	}
	return tok, nil
}
