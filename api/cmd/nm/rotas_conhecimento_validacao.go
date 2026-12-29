package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/importada"
)

// Spec 091, 2ª rodada: GET /v1/conhecimento/tarefas/{tarefa} e GET /v1/conhecimento/validacao (handlers em
// internal/conhecimento); o cruzamento do acervo com as tarefas do NM é do tarefa/importada.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return rotasConhecimentoValidacao(d.usuarios.Validador(), d.pool, d.m.base)
	})
}

func rotasConhecimentoValidacao(v sessao.Validador, pool *pgxpool.Pool, base *conhecimento.Servico) []rota.Rota {
	raioX := func(ctx context.Context, tenant pgtype.UUID, tarefa string) (conhecimento.RaioXDaRota, error) {
		return importada.RaioXDaTarefa(ctx, pool, base, tenant, tarefa)
	}
	validar := func(ctx context.Context, tenant pgtype.UUID, arquivo string) (conhecimento.Validacao, error) {
		return importada.Validar(ctx, pool, base, tenant, arquivo)
	}
	return conhecimento.RotasValidacao(v, raioX, validar)
}
