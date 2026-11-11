package agente

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
)

// ErrVersaoNaoExiste é reverter para um número que o papel não tem: vira 404.
var ErrVersaoNaoExiste = errors.New("versão não existe")

// Publicar torna o rascunho a versão que atende; a anterior vira superada (cenários 28 e 29).
func (m *Modulo) Publicar(ctx context.Context, tenant, usuario pgtype.UUID, chave string) (Agente, error) {
	return m.publicar(ctx, tenant, usuario, chave, 0)
}

// Reverter copia a versão escolhida para o rascunho, descartando o atual, e publica (cenário 30).
func (m *Modulo) Reverter(ctx context.Context, tenant, usuario pgtype.UUID, chave string, numero int32) (Agente, error) {
	if numero < 1 {
		return Agente{}, ErrVersaoNaoExiste
	}
	return m.publicar(ctx, tenant, usuario, chave, numero)
}

// publicar confere de novo os bloqueios com a linha do agente travada; copiar > 0 é o reverter.
// O canal é lido antes da transação: a situação do canal pode perguntar à Meta, e chamada externa não fica com transação aberta.
func (m *Modulo) publicar(ctx context.Context, tenant, usuario pgtype.UUID, chave string, copiar int32) (Agente, error) {
	canal, err := m.canalConectado(ctx, tenant)
	if err != nil {
		return Agente{}, fmt.Errorf("canal conectado: %w", err)
	}
	return m.comAgenteTravado(ctx, tenant, chave, canal, func(q *db.Queries, c Chave) error {
		if copiar > 0 {
			_, err := q.CopiarParaRascunho(ctx, db.CopiarParaRascunhoParams{CriadaPor: usuario, TenantID: tenant, AgenteID: c.ID, Numero: copiar})
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrVersaoNaoExiste
			}
			if err != nil {
				return fmt.Errorf("copiar para o rascunho: %w", err)
			}
		}
		if err := m.conferirBloqueio(ctx, q, tenant, c.ID, canal); err != nil {
			return err
		}
		numero, err := q.PublicarRascunho(ctx, db.PublicarRascunhoParams{TenantID: tenant, AgenteID: c.ID, PublicadaPor: usuario})
		if err != nil {
			return fmt.Errorf("publicar rascunho: %w", err)
		}
		slog.InfoContext(ctx, "agente: versão publicada", "tenant_id", tenant.String(), "papel", c.Papel,
			"agente_id", c.ID.String(), "versao", numero)
		return nil
	})
}

func (m *Modulo) conferirBloqueio(ctx context.Context, q *db.Queries, tenant, id pgtype.UUID, canal bool) error {
	a, err := m.lerPapel(ctx, q, tenant, id, canal)
	if err != nil {
		return err
	}
	if a.BloqueioPublicar != "" {
		return &ErroBloqueio{Motivo: a.BloqueioPublicar}
	}
	return nil
}
