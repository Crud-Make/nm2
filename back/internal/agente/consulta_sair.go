package agente

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/back/internal/aviso"
)

// Por que a consulta fechou quando a conversa saiu do agente; vai no texto do evento.
const (
	fechouAoAssumir = "Alguém da equipe assumiu a conversa."
	fechouComEquipe = "A conversa passou para a equipe."
	fechouOptOut    = "O cliente pediu para não receber mensagens."
)

// FecharConsultaAoPassar roda na transação de quem passa a conversa ao humano: a consulta aberta fecha como assumida.
func FecharConsultaAoPassar(ctx context.Context, tx pgx.Tx, tenant, conv pgtype.UUID) error {
	return fecharConsultaDaConversa(ctx, tx, db.FecharConsultasDaConversaParams{
		StatusNovo: ConsultaAssumida, TenantID: tenant, ConversaID: conv, Quem: QuemSistema, Texto: fechouComEquipe,
	})
}

// fecharConsultaDaConversa fecha a aberta com o evento e resolve o aviso dela; sem aberta não é erro.
func fecharConsultaDaConversa(ctx context.Context, tx pgx.Tx, p db.FecharConsultasDaConversaParams) error {
	ids, err := db.New(tx).FecharConsultasDaConversa(ctx, p)
	if err != nil {
		return fmt.Errorf("fechar consulta da conversa: %w", err)
	}
	if len(ids) == 0 {
		return nil
	}
	if err := aviso.Resolver(ctx, tx, p.TenantID, aviso.ConsultaEquipe, p.ConversaID); err != nil {
		return fmt.Errorf("resolver aviso da consulta: %w", err)
	}
	for _, id := range ids { // a consulta fecha uma vez só: a chave é o id dela
		if err := publicarConsulta(ctx, tx, EventoFechada, id.String(), p.TenantID, id, p.ConversaID); err != nil {
			return err
		}
		slog.InfoContext(ctx, EventoConsultaFechada, "tenant_id", p.TenantID.String(), "consulta_id", id.String(),
			"status", p.StatusNovo, "quem", p.Quem)
	}
	return nil
}
