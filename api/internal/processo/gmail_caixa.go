package processo

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/gmail"
	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// ErrGmailDesconectado avisa que o escritório não tem Gmail conectado (ou o app do Google está desligado).
var ErrGmailDesconectado = errors.New("gmail do escritório não conectado")

// CaixaGmail abre a caixa do Gmail conectado do tenant para leitura (agente de e-mail do chat da equipe).
func (m *Modulo) CaixaGmail(ctx context.Context, tenantID pgtype.UUID) (*gmail.Caixa, error) {
	if m.gmail == nil {
		return nil, ErrGmailDesconectado
	}
	conta, err := db.New(m.pool).LerContaGmail(ctx, tenantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrGmailDesconectado
	}
	if err != nil {
		return nil, fmt.Errorf("ler conta do gmail: %w", err)
	}
	return m.caixaGmail(ctx, tenantID, conta.TokenCifrado)
}
