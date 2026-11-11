package producao

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/processo"
)

// conferirMovimentacao confere a movimentação de origem com o tenant da sessão antes de gravar, para o id de
// outro escritório (ou de outro processo) virar 404 e não erro de FK (spec 034, cenários 25 e 27).
func conferirMovimentacao(ctx context.Context, b Banco, tenantID pgtype.UUID, p Pedido) error {
	if !p.MovimentacaoID.Valid {
		return nil
	}
	m, err := processo.VerMovimentacao(ctx, b, tenantID, p.MovimentacaoID)
	if errors.Is(err, processo.ErrNaoEncontrada) {
		return ErrMovimentacaoNaoEncontrada
	}
	if err != nil {
		return fmt.Errorf("ler movimentação: %w", err)
	}
	if p.ProcessoID.Valid && m.ProcessoID != p.ProcessoID {
		return ErrMovimentacaoNaoEncontrada
	}
	return nil
}
