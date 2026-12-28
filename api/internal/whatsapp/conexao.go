package whatsapp

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"time"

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
	numero := c.NumeroExibido.String
	if numero == "" && c.TemToken {
		numero = e.preencherNumero(ctx, tenantID, c.ID)
	}
	if numero == "" {
		numero = c.PhoneNumberID
	}
	return meta.Situacao{
		Existe: true, Conta: numero, TemToken: c.TemToken,
		GravadoEm: c.TokenGravadoEm.Time, CaiuEm: c.CaiuEm.Time,
	}, nil
}

// preencherNumero pergunta à Meta o número como a pessoa lê, uma vez, e guarda; falhar só deixa o id no cartão.
func (e *Envio) preencherNumero(ctx context.Context, tenantID, canalID pgtype.UUID) string {
	ctx, cancelar := context.WithTimeout(ctx, prazoDoNome)
	defer cancelar()
	c, err := e.canalDoNumero(ctx, tenantID, canalID)
	if err != nil {
		return ""
	}
	numero, err := meta.IDDaConta(ctx, e.http, e.base+"/"+c.phoneNumberID+"?fields=display_phone_number", c.token, "display_phone_number")
	if err == nil {
		err = db.New(e.pool).GravarNumeroExibido(ctx, db.GravarNumeroExibidoParams{
			NumeroExibido: pgtype.Text{String: numero, Valid: true}, TenantID: tenantID, PhoneNumberID: c.phoneNumberID,
		})
	}
	if err != nil {
		slog.WarnContext(ctx, "número do whatsapp não lido na Meta", "erro", err)
		return ""
	}
	return numero
}

// prazoDoNome é curto: o cartão de Conexões não espera a Meta.
const prazoDoNome = 3 * time.Second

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

// anotarQueda grava caiu_em no número cujo token a Meta recusou por vencido (erro 190) e abre o aviso dele na Central.
func (e *Envio) anotarQueda(ctx context.Context, tenantID, canalID pgtype.UUID, errEnvio error) {
	if !meta.AcessoVencido(errEnvio) {
		return
	}
	var n int
	err := pgx.BeginFunc(ctx, e.pool, func(tx pgx.Tx) error {
		ids, err := db.New(tx).MarcarCaiu(ctx, db.MarcarCaiuParams{TenantID: tenantID, ID: canalID})
		if err != nil {
			return fmt.Errorf("marcar queda: %w", err)
		}
		n = len(ids)
		return abrirQueda(ctx, tx, tenantID, ids)
	})
	if err != nil {
		slog.ErrorContext(ctx, "whatsapp: marcar queda", "erro", err)
		return
	}
	if n > 0 {
		slog.InfoContext(ctx, "conexao.caiu.v1", "canal", "whatsapp", "tenant_id", tenantID.String())
	}
}
