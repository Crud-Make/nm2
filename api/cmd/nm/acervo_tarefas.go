package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/agente/analise"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/controladoria/dossie"
	"github.com/Crud-Make/nm2/api/internal/painel"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/importada"
)

// Liga as ferramentas do acervo às tarefas importadas do ClickUp (tarefa/importada, spec 091).

func verTarefaClickUp(pool *pgxpool.Pool) acervo.TarefaPorIDBase {
	return func(ctx context.Context, quem sessao.Identidade, id string) (any, error) {
		return importada.Ler(ctx, pool, quem, id)
	}
}

// historicoDoCliente liga ver_historico_do_cliente à leitura que junta pasta, tarefas, processos e audiências (spec 115, item 14b).
func historicoDoCliente(pool *pgxpool.Pool) acervo.HistoricoDoClienteBase {
	return func(ctx context.Context, quem sessao.Identidade, p acervo.PedidoDoHistorico) (any, error) {
		return dossie.Ler(ctx, pool, quem, p)
	}
}

// leiturasComuns são as que toda área que atende a equipe oferece (spec 117, item 3), cada uma igual à da área dona.
func leiturasComuns(pool *pgxpool.Pool, o *painel.Operador) []equipe.LeituraComum {
	return append([]equipe.LeituraComum{analise.LeituraDaOperacao(o)}, acervo.LeiturasDoNM(historicoDoCliente(pool), verTarefaClickUp(pool))...)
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
