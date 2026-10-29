package agente

import (
	"context"
	"fmt"
	"log/slog"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/aviso"
)

// acaoFechar é o código da resposta no evento consulta.respondida.v1 quando o agente fecha (cenário 11).
const acaoFechar = "fechar"

// FecharConsulta fecha a consulta aberta quando o cliente resolveu sozinho, registrando quem fechou (cenário 11).
func FecharConsulta(ctx context.Context, pool *pgxpool.Pool, p PedidoMudanca) (Consulta, error) {
	if p.Texto == "" || utf8.RuneCountInString(p.Texto) > motivoFecharMaximo {
		return Consulta{}, &ErroCampo{"motivo", "informe o motivo, até 1000 caracteres"}
	}
	c, err := transicionar(ctx, pool, p, EventoFechada, func(q *db.Queries) (db.Consulta, error) {
		return q.FecharConsulta(ctx, db.FecharConsultaParams{StatusNovo: ConsultaResolvida, TenantID: p.Tenant, ID: p.Consulta})
	})
	if err != nil {
		return Consulta{}, err
	}
	slog.InfoContext(ctx, EventoConsultaRespondida, "tenant_id", p.Tenant.String(), "consulta_id", p.Consulta.String(),
		"acao", acaoFechar, "por", quemFez(p.Usuario))
	return c, nil
}

// avisoDaTransicao: esperando a equipe, o aviso abre (o repetido é descartado); fechada, o aviso da conversa resolve.
func avisoDaTransicao(ctx context.Context, tx pgx.Tx, c db.Consulta) error {
	switch c.Status {
	case ConsultaAguardandoEquipe:
		return avisarEquipe(ctx, tx, c)
	case ConsultaAguardandoCliente:
		return nil
	}
	if err := aviso.Resolver(ctx, tx, c.TenantID, aviso.ConsultaEquipe, c.ConversaID); err != nil {
		return fmt.Errorf("resolver aviso da consulta: %w", err)
	}
	return nil
}
