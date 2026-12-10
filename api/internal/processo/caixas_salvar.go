package processo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// Erros das caixas que viram 400, 404 e 409 na rota.
var (
	ErrCaixaInvalida  = errors.New("caixa inválida")
	ErrCaixaRepetida  = errors.New("e-mail já cadastrado")
	ErrCaixaNaoAchada = errors.New("caixa não encontrada")
)

// NovaCaixa é o cadastro feito pelo admin.
type NovaCaixa struct {
	Nome          string
	EmailOrigem   string
	ResponsavelID pgtype.UUID
}

// CriarCaixa cadastra o e-mail de origem (minúsculo); o responsável precisa ser do escritório.
func CriarCaixa(ctx context.Context, b Banco, tenantID pgtype.UUID, n NovaCaixa) (CaixaMovimentacao, error) {
	nome, email := strings.TrimSpace(n.Nome), strings.ToLower(strings.TrimSpace(n.EmailOrigem))
	if !nomeValido(nome) || !strings.Contains(email, "@") || len(email) > 254 {
		return CaixaMovimentacao{}, ErrCaixaInvalida
	}
	if err := conferirResponsavel(ctx, b, tenantID, n.ResponsavelID); err != nil {
		return CaixaMovimentacao{}, err
	}
	id, err := db.New(b).CriarCaixaMovimentacao(ctx, db.CriarCaixaMovimentacaoParams{
		TenantID: tenantID, Nome: nome, EmailOrigem: email, ResponsavelID: n.ResponsavelID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return CaixaMovimentacao{}, ErrCaixaRepetida
	}
	if err != nil {
		return CaixaMovimentacao{}, fmt.Errorf("criar caixa de movimentação: %w", err)
	}
	return CaixaMovimentacao{ID: id, Nome: nome, EmailOrigem: email, ResponsavelID: n.ResponsavelID, Ativa: true}, nil
}

func nomeValido(nome string) bool {
	return nome != "" && utf8.RuneCountInString(nome) <= 120
}

func conferirResponsavel(ctx context.Context, b Banco, tenantID, id pgtype.UUID) error {
	if !id.Valid {
		return nil
	}
	ok, err := db.New(b).ResponsavelDoEscritorio(ctx, db.ResponsavelDoEscritorioParams{TenantID: tenantID, ID: id})
	if err != nil {
		return fmt.Errorf("conferir responsável: %w", err)
	}
	if !ok {
		return ErrCaixaInvalida
	}
	return nil
}
