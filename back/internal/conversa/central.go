package conversa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/aviso"
)

// Transacional é o pool ou uma transação: quem grava o fato e o aviso da Central junto (decisão 001).
type Transacional interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// abrirAguardando põe na Central a conversa passada ao humano (spec 013, item 13) e avisa os webhooks (spec 017).
func abrirAguardando(ctx context.Context, tx pgx.Tx, tenantID pgtype.UUID, motivo string, ids []pgtype.UUID) error {
	novos := make([]aviso.Novo, len(ids))
	for i, id := range ids {
		novos[i] = aviso.Novo{
			TenantID: tenantID, Tipo: aviso.ConversaAguardando, Gravidade: aviso.Atencao,
			Titulo: "Conversa aguardando atendente", Corpo: "A IA passou a conversa para um atendente.",
			RefTipo: "conversa", RefID: id,
		}
	}
	if err := aviso.AbrirLote(ctx, tx, novos); err != nil {
		return fmt.Errorf("aviso da conversa aguardando: %w", err)
	}
	return emitirPassadas(ctx, tx, tenantID, motivo, ids)
}

// abrirPresas põe na Central um aviso por escritório da rodada; o dedup do banco segura as rodadas seguintes.
func abrirPresas(ctx context.Context, tx pgx.Tx, tenants map[pgtype.UUID]struct{}) error {
	novos := make([]aviso.Novo, 0, len(tenants))
	for t := range tenants {
		novos = append(novos, aviso.Novo{
			TenantID: t, Tipo: aviso.MensagemPresa, Gravidade: aviso.Atencao,
			Titulo: "Mensagens não confirmadas pela Meta", Corpo: "Confira na Caixa antes de reenviar.",
		})
	}
	if err := aviso.AbrirLote(ctx, tx, novos); err != nil {
		return fmt.Errorf("aviso de mensagem presa: %w", err)
	}
	return nil
}
