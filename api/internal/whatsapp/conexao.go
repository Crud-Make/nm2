package whatsapp

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/meta"
	"github.com/Crud-Make/nm2/api/internal/whatsapp/internal/db"
)

// Situacao é o cartão do WhatsApp em Conexões; sem canal cadastrado, Existe=false.
func (e *Envio) Situacao(ctx context.Context, tenantID pgtype.UUID) (meta.Situacao, error) {
	c, err := db.New(e.pool).SituacaoCanal(ctx, tenantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return meta.Situacao{}, nil
	}
	if err != nil {
		return meta.Situacao{}, fmt.Errorf("situação do canal whatsapp: %w", err)
	}
	return meta.Situacao{
		Existe: true, Conta: c.PhoneNumberID, TemToken: c.TemToken,
		GravadoEm: c.TokenGravadoEm.Time, CaiuEm: c.CaiuEm.Time,
	}, nil
}

// TrocarToken confere na Meta que o token é do número do escritório e só então grava (cifrado).
// Canal inexistente: ErrCanalDesconhecido. Token recusado, de outra conta ou Meta fora: erros de meta, nada gravado.
func (e *Envio) TrocarToken(ctx context.Context, tenantID pgtype.UUID, token string) error {
	c, err := db.New(e.pool).SituacaoCanal(ctx, tenantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrCanalDesconhecido
	}
	if err != nil {
		return fmt.Errorf("canal do whatsapp: %w", err)
	}
	endereco := e.base + "/" + url.PathEscape(c.PhoneNumberID) + "?fields=id"
	if err := meta.ConferirConta(ctx, e.http, endereco, token, "id", c.PhoneNumberID); err != nil {
		return fmt.Errorf("conferir token do whatsapp: %w", err)
	}
	return e.GravarToken(ctx, tenantID, c.PhoneNumberID, token)
}

// anotarQueda grava caiu_em quando a Meta recusou o envio por token vencido (erro 190).
func (e *Envio) anotarQueda(ctx context.Context, tenantID pgtype.UUID, errEnvio error) {
	if !meta.AcessoVencido(errEnvio) {
		return
	}
	n, err := db.New(e.pool).MarcarCaiu(ctx, tenantID)
	if err != nil {
		slog.ErrorContext(ctx, "whatsapp: marcar queda", "erro", err)
		return
	}
	if n > 0 {
		slog.InfoContext(ctx, "conexao.caiu.v1", "canal", "whatsapp", "tenant_id", tenantID.String())
	}
}
