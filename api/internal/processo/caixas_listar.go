package processo

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// CaixaMovimentacao é o e-mail de um advogado que encaminha os avisos para o Outlook conectado (contrato).
type CaixaMovimentacao struct {
	ID               pgtype.UUID        `json:"id"`
	Nome             string             `json:"nome"`
	EmailOrigem      string             `json:"emailOrigem"`
	ResponsavelID    pgtype.UUID        `json:"responsavelId"`
	Ativa            bool               `json:"ativa"`
	TotalRecebidas   int64              `json:"totalRecebidas"`
	UltimaRecebidaEm pgtype.Timestamptz `json:"ultimaRecebidaEm"`
}

// CaixasMovimentacao é a tela: as caixas e o endereço para onde encaminhar (nil sem Outlook conectado).
type CaixasMovimentacao struct {
	EncaminharPara *string             `json:"encaminharPara"`
	Caixas         []CaixaMovimentacao `json:"caixas"`
}

// ListarCaixas devolve as caixas do escritório com o total e a última movimentação recebida por cada uma.
func ListarCaixas(ctx context.Context, b Banco, tenantID pgtype.UUID) (CaixasMovimentacao, error) {
	q := db.New(b)
	linhas, err := q.ListarCaixasMovimentacao(ctx, tenantID)
	if err != nil {
		return CaixasMovimentacao{}, fmt.Errorf("listar caixas de movimentação: %w", err)
	}
	out := CaixasMovimentacao{Caixas: make([]CaixaMovimentacao, 0, len(linhas))}
	for _, l := range linhas {
		out.Caixas = append(out.Caixas, CaixaMovimentacao{
			ID: l.ID, Nome: l.Nome, EmailOrigem: l.EmailOrigem, ResponsavelID: l.ResponsavelID, Ativa: l.Ativa,
			TotalRecebidas: l.TotalRecebidas, UltimaRecebidaEm: l.UltimaRecebidaEm,
		})
	}
	s, err := q.SituacaoEmail(ctx, db.SituacaoEmailParams{TenantID: tenantID, Provedor: provedor})
	if errors.Is(err, pgx.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return CaixasMovimentacao{}, fmt.Errorf("ler outlook conectado: %w", err)
	}
	out.EncaminharPara = &s.Endereco
	return out, nil
}
