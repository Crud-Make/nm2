package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/importada"
)

// Liga as ferramentas do acervo às tarefas importadas do ClickUp (tarefa/importada, spec 091).

func verTarefaClickUp(pool *pgxpool.Pool) acervo.TarefaPorIDBase {
	return func(ctx context.Context, quem sessao.Identidade, id string) (any, error) {
		return importada.Ler(ctx, pool, quem, id)
	}
}

func auditarAcervo(pool *pgxpool.Pool, base *conhecimento.Servico) acervo.AuditarBase {
	return func(ctx context.Context, tenant pgtype.UUID) (any, error) {
		return importada.Auditar(ctx, pool, base, tenant)
	}
}

func validarFragmentos(pool *pgxpool.Pool, base *conhecimento.Servico) acervo.ValidarBase {
	return func(ctx context.Context, tenant pgtype.UUID, arquivo string) (any, error) {
		return importada.ValidarFragmentos(ctx, pool, base, tenant, arquivo)
	}
}

func comLinksDasTarefas(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, ts []acervo.Trecho) error {
	return importada.LigarTrechos(ctx, pool, leitorDe(ctx, tenant), ts)
}
