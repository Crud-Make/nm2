package instagram

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/instagram/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/meta"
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
	usuario := c.Usuario.String
	if usuario == "" && c.TemToken {
		usuario = e.preencherUsuario(ctx, tenantID)
	}
	return meta.Situacao{
		Existe: true, Conta: conta(c.IgContaID, usuario), TemToken: c.TemToken,
		GravadoEm: c.TokenGravadoEm.Time, CaiuEm: c.CaiuEm.Time,
	}, nil
}

// preencherUsuario busca o @ uma vez (token gravado antes da coluna existir); falhar só deixa o id no cartão.
func (e *Envio) preencherUsuario(ctx context.Context, tenantID pgtype.UUID) string {
	ctx, cancelar := context.WithTimeout(ctx, 3*time.Second)
	defer cancelar()
	c, err := e.canal(ctx, tenantID)
	if err != nil {
		return ""
	}
	e.gravarUsuario(ctx, tenantID, c.igContaID, c.token)
	lido, err := db.New(e.pool).SituacaoCanal(ctx, tenantID)
	if err != nil {
		return ""
	}
	return lido.Usuario.String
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
	if err := e.GravarToken(ctx, tenantID, c.IgContaID, token); err != nil {
		return err
	}
	e.gravarUsuario(ctx, tenantID, c.IgContaID, token)
	return nil
}

// gravarUsuario guarda o @ da conta para o cartão; falhar aqui não desfaz o token já gravado.
func (e *Envio) gravarUsuario(ctx context.Context, tenantID pgtype.UUID, igContaID, token string) {
	usuario, err := meta.IDDaConta(ctx, e.http, e.base+"/me?fields=username", token, "username")
	if err == nil {
		err = db.New(e.pool).GravarUsuario(ctx, db.GravarUsuarioParams{Usuario: pgtype.Text{String: usuario, Valid: true}, TenantID: tenantID, IgContaID: igContaID})
	}
	if err != nil {
		slog.WarnContext(ctx, "@ do instagram não gravado", "erro", err)
	}
}

// conta é o que o cartão mostra: o @ quando já se sabe, senão o id da conta.
func conta(igContaID, usuario string) string {
	if usuario == "" {
		return igContaID
	}
	return "@" + usuario
}

// anotarQueda grava caiu_em quando a Meta recusou o envio por token vencido (erro 190) e abre o aviso na Central.
func (e *Envio) anotarQueda(ctx context.Context, tenantID pgtype.UUID, errEnvio error) {
	if !meta.AcessoVencido(errEnvio) {
		return
	}
	var n int
	err := pgx.BeginFunc(ctx, e.pool, func(tx pgx.Tx) error {
		ids, err := db.New(tx).MarcarCaiu(ctx, tenantID)
		if err != nil {
			return fmt.Errorf("marcar queda: %w", err)
		}
		n = len(ids)
		return abrirQueda(ctx, tx, tenantID, ids)
	})
	if err != nil {
		slog.ErrorContext(ctx, "instagram: marcar queda", "erro", err)
		return
	}
	if n > 0 {
		slog.InfoContext(ctx, "conexao.caiu.v1", "canal", "instagram", "tenant_id", tenantID.String())
	}
}
