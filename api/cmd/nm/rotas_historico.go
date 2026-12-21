package main

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// Consulta estruturada do Caco (spec 094): fotografias, registros, permissões e reconciliação do módulo historico,
// mais a chave liga/desliga do Caco. Sem CHAVE_CIFRA válida, só a chave sobe (o historico cifra original e cursor).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		v := d.usuarios.Validador()
		chave := agente.NovaConsultaEstruturada(d.pool, orquestrador.GravarRegistro(d.pool))
		rotas := chave.Rotas(v)
		h, err := moduloHistorico(d.cfg, d.pool, d.m.base)
		if err != nil {
			slog.Error("historico: chave de cifra; rotas da spec 094 fora", "erro", err)
			return rotas
		}
		rotas = append(rotas, h.RotasFotografias(v)...)
		rotas = append(rotas, h.RotasRegistros(v)...)
		return append(rotas, h.RotasPermissoes(v)...)
	})
}

// moduloHistorico monta o módulo historico com as fontes dos módulos donos, a chave do Caco e o auditor do
// orquestrador (origem http nas rotas).
func moduloHistorico(cfg config.Config, pool *pgxpool.Pool, base *conhecimento.Servico) (*historico.Modulo, error) {
	c, err := cifra.New(cfg.ChaveCifra)
	if err != nil {
		return nil, err
	}
	chave := agente.NovaConsultaEstruturada(pool, nil)
	m := historico.New(pool, c, cfg.MidiaDir, fontesDoHistorico(pool, base), chave.Ligada, orquestrador.AuditorHistorico(pool))
	// sem a chave do HMAC as rotas sobem e só a carga recusa (spec 094); o erro não leva a chave
	if len(cfg.HistoricoHMACChave) > 0 {
		if err := m.UsarChaveHMAC(cfg.HistoricoHMACChave); err != nil {
			return nil, err
		}
	}
	return m, nil
}

// fontesDoHistorico adapta as leituras de tarefa, controladoria e conhecimento aos tipos do historico (decisão 003:19:
// o historico não lê tabela alheia).
func fontesDoHistorico(pool *pgxpool.Pool, base *conhecimento.Servico) historico.Fontes {
	return comNomesDoHistorico(pool, historico.Fontes{
		TarefasDoMapa: func(ctx context.Context, t pgtype.UUID, ids []string) (map[string]historico.TarefaDoMapa, error) {
			m, err := tarefa.TarefasDoMapa(ctx, pool, t, ids)
			return converterMapa(m, func(v tarefa.DoMapa) historico.TarefaDoMapa { return historico.TarefaDoMapa(v) }), err
		},
		EspacosVisiveis: func(ctx context.Context, quem sessao.Identidade) ([]pgtype.UUID, error) {
			return tarefa.EspacosVisiveis(ctx, pool, quem)
		},
		ClientesTravados: func(ctx context.Context, t pgtype.UUID) ([]pgtype.UUID, error) {
			return controladoria.ClientesTravados(ctx, pool, t)
		},
		ClientesValidos: func(ctx context.Context, t pgtype.UUID) ([]pgtype.UUID, error) {
			return controladoria.ClientesValidos(ctx, pool, t)
		},
		FontesDasTarefas: func(ctx context.Context, quem sessao.Identidade, ids []string) (map[string][]historico.FonteAcervo, error) {
			m, err := base.FontesDasTarefas(ctx, quem, ids)
			return converterMapa(m, fontesDoAcervo), err
		},
		TarefasNoAcervo: func(ctx context.Context, t pgtype.UUID) (map[string]historico.SituacaoAcervo, error) {
			m, err := base.TarefasNoAcervo(ctx, t)
			return converterMapa(m, func(v conhecimento.SituacaoNoAcervo) historico.SituacaoAcervo { return historico.SituacaoAcervo(v) }), err
		},
		TarefasAtuais: func(ctx context.Context, quem sessao.Identidade) ([]historico.RegistroAtual, error) {
			ts, err := tarefa.TarefasAtuais(ctx, pool, quem)
			out := make([]historico.RegistroAtual, len(ts))
			for i, x := range ts {
				out[i] = historico.RegistroAtual(x)
			}
			return out, err
		},
		SituacaoNaImportacao: func(ctx context.Context, t pgtype.UUID, ids []string) (map[string]historico.SituacaoImportacao, error) {
			m, err := tarefa.SituacaoNaImportacao(ctx, pool, t, ids)
			return converterMapa(m, func(v tarefa.SituacaoImportacao) historico.SituacaoImportacao { return historico.SituacaoImportacao(v) }), err
		},
	})
}

// comNomesDoHistorico liga as fontes de nome (usuário, espaço e cliente), só para exibição nas telas do histórico.
func comNomesDoHistorico(pool *pgxpool.Pool, f historico.Fontes) historico.Fontes {
	f.NomesDeUsuarios = func(ctx context.Context, t pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
		return usuario.NomesDeUsuarios(ctx, pool, t, ids)
	}
	f.NomesDeEspacos = func(ctx context.Context, t pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
		return tarefa.NomesDeEspacos(ctx, pool, t, ids)
	}
	f.NomesDeClientes = func(ctx context.Context, t pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
		return controladoria.NomesDeClientes(ctx, pool, t, ids)
	}
	return f
}

// fontesDoAcervo troca o tipo das fontes do conhecimento pelo do historico.
func fontesDoAcervo(fs []conhecimento.FonteDaTarefa) []historico.FonteAcervo {
	out := make([]historico.FonteAcervo, len(fs))
	for i, f := range fs {
		out[i] = historico.FonteAcervo(f)
	}
	return out
}

// converterMapa troca o tipo dos valores de um mapa (nil continua nil).
func converterMapa[A, B any](m map[string]A, f func(A) B) map[string]B {
	if m == nil {
		return nil
	}
	out := make(map[string]B, len(m))
	for k, v := range m {
		out[k] = f(v)
	}
	return out
}
