package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Spec 091, 2ª rodada: GET /v1/conhecimento/tarefas/{tarefa} e GET /v1/conhecimento/validacao (handlers em
// internal/conhecimento); aqui só o cruzamento do acervo com as tarefas do NM.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return rotasConhecimentoValidacao(d.usuarios.Validador(), d.pool, d.m.base)
	})
}

func (x raioXComTarefa) Base() conhecimento.RaioXTarefa { return x.RaioXTarefa }
func (x raioXComTarefa) NoNM() bool                     { return x.TarefaNoNM != nil }

func rotasConhecimentoValidacao(v sessao.Validador, pool *pgxpool.Pool, base *conhecimento.Servico) []rota.Rota {
	raioX := func(ctx context.Context, tenant pgtype.UUID, tarefa string) (conhecimento.RaioXDaRota, error) {
		return raioXDaTarefa(ctx, pool, base, tenant, tarefa)
	}
	validar := func(ctx context.Context, tenant pgtype.UUID, arquivo string) (conhecimento.Validacao, error) {
		return relatorioDeValidacao(ctx, pool, base, tenant, arquivo)
	}
	return conhecimento.RotasValidacao(v, raioX, validar)
}
