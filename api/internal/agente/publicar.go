package agente

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
)

// ErrVersaoNaoExiste é reverter para um número que o papel não tem: vira 404.
var ErrVersaoNaoExiste = errors.New("versão não existe")

// Publicar torna o rascunho a versão que atende; a anterior vira superada (cenários 28 e 29).
func (m *Modulo) Publicar(ctx context.Context, tenant, usuario pgtype.UUID, papel string) (Agente, error) {
	return m.publicar(ctx, tenant, usuario, papel, 0)
}

// Reverter copia a versão escolhida para o rascunho, descartando o atual, e publica (cenário 30).
func (m *Modulo) Reverter(ctx context.Context, tenant, usuario pgtype.UUID, papel string, numero int32) (Agente, error) {
	if numero < 1 {
		return Agente{}, ErrVersaoNaoExiste
	}
	return m.publicar(ctx, tenant, usuario, papel, numero)
}

// publicar confere de novo os bloqueios com a linha do agente travada; copiar > 0 é o reverter.
// O canal é lido antes da transação: a situação do canal pode perguntar à Meta, e chamada externa não fica com transação aberta.
func (m *Modulo) publicar(ctx context.Context, tenant, usuario pgtype.UUID, papel string, copiar int32) (Agente, error) {
	if err := conferirPapel(papel); err != nil {
		return Agente{}, err
	}
	canal, err := m.canalConectado(ctx, tenant)
	if err != nil {
		return Agente{}, fmt.Errorf("canal conectado: %w", err)
	}
	err = m.comAgenteTravado(ctx, tenant, papel, func(q *db.Queries, agente pgtype.UUID) error {
		if copiar > 0 {
			_, err := q.CopiarParaRascunho(ctx, db.CopiarParaRascunhoParams{CriadaPor: usuario, TenantID: tenant, AgenteID: agente, Numero: copiar})
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrVersaoNaoExiste
			}
			if err != nil {
				return fmt.Errorf("copiar para o rascunho: %w", err)
			}
		}
		if err := m.conferirBloqueio(ctx, q, tenant, papel, canal); err != nil {
			return err
		}
		numero, err := q.PublicarRascunho(ctx, db.PublicarRascunhoParams{TenantID: tenant, AgenteID: agente, PublicadaPor: usuario})
		if err != nil {
			return fmt.Errorf("publicar rascunho: %w", err)
		}
		slog.InfoContext(ctx, "agente: versão publicada", "tenant_id", tenant.String(), "papel", papel, "versao", numero)
		return nil
	})
	if err != nil {
		return Agente{}, err
	}
	return m.Ler(ctx, tenant, papel)
}

func (m *Modulo) conferirBloqueio(ctx context.Context, q *db.Queries, tenant pgtype.UUID, papel string, canal bool) error {
	as, err := m.lerAtuais(ctx, q, tenant, canal)
	if err != nil {
		return err
	}
	for _, a := range as {
		if a.Papel == papel && a.BloqueioPublicar != "" {
			return &ErroBloqueio{Motivo: a.BloqueioPublicar}
		}
	}
	return nil
}
