package processo

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// MudancaCaixa: campo nil fica como está; MudarResponsavel distingue "tirar o responsável" de "não mexer".
type MudancaCaixa struct {
	Nome             *string
	MudarResponsavel bool
	ResponsavelID    pgtype.UUID
	Ativa            *bool
}

// AtualizarCaixa muda nome, responsável ou liga e desliga; devolve a caixa como a lista mostra.
func AtualizarCaixa(ctx context.Context, b Banco, tenantID, id pgtype.UUID, m MudancaCaixa) (CaixaMovimentacao, error) {
	p := db.AtualizarCaixaMovimentacaoParams{TenantID: tenantID, ID: id, MudarResponsavel: m.MudarResponsavel, ResponsavelID: m.ResponsavelID}
	if m.Nome != nil {
		nome := strings.TrimSpace(*m.Nome)
		if !nomeValido(nome) {
			return CaixaMovimentacao{}, ErrCaixaInvalida
		}
		p.Nome = pgtype.Text{String: nome, Valid: true}
	}
	if m.Ativa != nil {
		p.Ativa = pgtype.Bool{Bool: *m.Ativa, Valid: true}
	}
	if m.MudarResponsavel {
		if err := conferirResponsavel(ctx, b, tenantID, m.ResponsavelID); err != nil {
			return CaixaMovimentacao{}, err
		}
	}
	n, err := db.New(b).AtualizarCaixaMovimentacao(ctx, p)
	if err != nil {
		return CaixaMovimentacao{}, fmt.Errorf("atualizar caixa de movimentação: %w", err)
	}
	if n == 0 {
		return CaixaMovimentacao{}, ErrCaixaNaoAchada
	}
	return caixaPorID(ctx, b, tenantID, id)
}

// RemoverCaixa apaga a caixa; as movimentações ficam, sem caixa.
func RemoverCaixa(ctx context.Context, b Banco, tenantID, id pgtype.UUID) error {
	n, err := db.New(b).RemoverCaixaMovimentacao(ctx, db.RemoverCaixaMovimentacaoParams{TenantID: tenantID, ID: id})
	if err != nil {
		return fmt.Errorf("remover caixa de movimentação: %w", err)
	}
	if n == 0 {
		return ErrCaixaNaoAchada
	}
	return nil
}

func caixaPorID(ctx context.Context, b Banco, tenantID, id pgtype.UUID) (CaixaMovimentacao, error) {
	todas, err := ListarCaixas(ctx, b, tenantID)
	if err != nil {
		return CaixaMovimentacao{}, err
	}
	for _, c := range todas.Caixas {
		if c.ID == id {
			return c, nil
		}
	}
	return CaixaMovimentacao{}, ErrCaixaNaoAchada
}
