package instagram

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/instagram/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/meta"
)

// Situacao é o cartão do Instagram em Conexões; sem canal cadastrado, Existe=false.
func (e *Envio) Situacao(ctx context.Context, tenantID pgtype.UUID) (meta.Situacao, error) {
	c, err := db.New(e.pool).SituacaoCanal(ctx, tenantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return meta.Situacao{}, nil
	}
	if err != nil {
		return meta.Situacao{}, fmt.Errorf("situação do canal instagram: %w", err)
	}
	return meta.Situacao{
		Existe: true, Conta: c.IgContaID, TemToken: c.TemToken,
		GravadoEm: c.TokenGravadoEm.Time, CaiuEm: c.CaiuEm.Time,
	}, nil
}

// TrocarToken confere na Meta que o token é da conta do escritório e só então grava (cifrado).
// Canal inexistente: ErrCanalDesconhecido. Token recusado, de outra conta ou Meta fora: erros de meta, nada gravado.
func (e *Envio) TrocarToken(ctx context.Context, tenantID pgtype.UUID, token string) error {
	c, err := db.New(e.pool).SituacaoCanal(ctx, tenantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrCanalDesconhecido
	}
	if err != nil {
		return fmt.Errorf("canal do instagram: %w", err)
	}
	endereco := e.base + "/me?fields=user_id"
	if err := meta.ConferirConta(ctx, e.http, endereco, token, "user_id", c.IgContaID); err != nil {
		return fmt.Errorf("conferir token do instagram: %w", err)
	}
	return e.GravarToken(ctx, tenantID, c.IgContaID, token)
}

// anotarQueda grava caiu_em quando a Meta recusou o envio por token vencido (erro 190).
func (e *Envio) anotarQueda(ctx context.Context, tenantID pgtype.UUID, errEnvio error) {
	if !meta.AcessoVencido(errEnvio) {
		return
	}
	n, err := db.New(e.pool).MarcarCaiu(ctx, tenantID)
	if err != nil {
		slog.ErrorContext(ctx, "instagram: marcar queda", "erro", err)
		return
	}
	if n > 0 {
		slog.InfoContext(ctx, "conexao.caiu.v1", "canal", "instagram", "tenant_id", tenantID.String())
	}
}
