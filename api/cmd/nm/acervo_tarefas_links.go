package main

import (
	"context"
	"fmt"
	"regexp"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
)

// Ligação do acervo com as tarefas importadas do ClickUp (spec 091, item 6): o mapa importacoes_mapa (módulo tarefa,
// 0138) leva o ID do ClickUp ao id da tarefa no NM. Leitura cruzada só leitura, como comLinksDoDrive.

// linkDaTarefa é a tela de tarefas com a tarefa aberta (web/src/app/rotas-do-juridico.tsx, ?aberto=<id>).
func linkDaTarefa(id string) string { return "/tarefas?aberto=" + id }

// linksDasTarefas devolve, para cada ID do ClickUp que virou tarefa no NM e ainda existe, o link da tarefa.
func linksDasTarefas(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, ids []string) (map[string]string, error) {
	links := map[string]string{}
	if len(ids) == 0 {
		return links, nil
	}
	rows, err := pool.Query(ctx, `SELECT m.id_externo, m.id_interno::text FROM importacoes_mapa m
		JOIN tarefas t ON t.tenant_id = m.tenant_id AND t.id = m.id_interno
		WHERE m.tenant_id = $1 AND m.fonte = 'clickup' AND m.tipo = 'tarefa' AND m.id_externo = ANY($2)`, tenant, ids)
	if err != nil {
		return nil, fmt.Errorf("links das tarefas: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var externo, interno string
		if err := rows.Scan(&externo, &interno); err != nil {
			return nil, fmt.Errorf("links das tarefas: %w", err)
		}
		links[externo] = linkDaTarefa(interno)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("links das tarefas: %w", err)
	}
	return links, nil
}

// tarefasDoAcervo conta as tarefas distintas dos trechos ativos que batem (ou não) com uma tarefa importada no NM.
func tarefasDoAcervo(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID) (ligadas, soltas int, err error) {
	err = pool.QueryRow(ctx, `WITH ids AS (
			SELECT DISTINCT t.tarefa_id FROM trechos_conhecimento t
			JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id AND f.versao_ativa_id = t.versao_id
			WHERE t.tenant_id = $1 AND t.tarefa_id IS NOT NULL AND f.estado <> 'arquivada')
		SELECT count(*) FILTER (WHERE ta.id IS NOT NULL)::integer, count(*) FILTER (WHERE ta.id IS NULL)::integer
		FROM ids
		LEFT JOIN importacoes_mapa m ON m.tenant_id = $1 AND m.fonte = 'clickup' AND m.tipo = 'tarefa' AND m.id_externo = ids.tarefa_id
		LEFT JOIN tarefas ta ON ta.tenant_id = m.tenant_id AND ta.id = m.id_interno`, tenant).Scan(&ligadas, &soltas)
	if err != nil {
		return 0, 0, fmt.Errorf("tarefas do acervo: %w", err)
	}
	return ligadas, soltas, nil
}

// auditoriaDoAcervo é a auditoria da base mais a conta das tarefas ligadas ao NM.
type auditoriaDoAcervo struct {
	conhecimento.Auditoria
	TarefasNoNM     int `json:"tarefasLigadasAoNM"`
	TarefasForaDoNM int `json:"tarefasSemTarefaNoNM"`
}

// auditarAcervo monta a auditar_acervo do Caco.
func auditarAcervo(pool *pgxpool.Pool, base *conhecimento.Servico) acervo.AuditarBase {
	return func(ctx context.Context, tenant pgtype.UUID) (any, error) {
		a, err := base.Auditar(ctx, tenant)
		if err != nil {
			return nil, err
		}
		r := auditoriaDoAcervo{Auditoria: a}
		r.TarefasNoNM, r.TarefasForaDoNM, err = tarefasDoAcervo(ctx, pool, tenant)
		if err != nil {
			return nil, err
		}
		return r, nil
	}
}

// validarFragmentos monta a validar_fragmentos do Caco (spec 091, "Correção e validação").
func validarFragmentos(base *conhecimento.Servico) acervo.ValidarBase {
	return func(ctx context.Context, tenant pgtype.UUID, arquivo string) (any, error) {
		return base.ValidarFragmentos(ctx, tenant, arquivo)
	}
}

// tarefaDoFragmento lê o ID do cabeçalho "[Tarefa <id>]" que a indexação põe em cada fragmento (spec 091, item 3).
var tarefaDoFragmento = regexp.MustCompile(`^\[Tarefa ([0-9a-z]+)\]`)

// comLinksDasTarefas põe nos trechos o link da tarefa importada no NM (spec 091, item 6); uma consulta por resposta.
func comLinksDasTarefas(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, ts []acervo.Trecho) error {
	ids := make([]string, 0, len(ts))
	for _, t := range ts {
		if m := tarefaDoFragmento.FindStringSubmatch(t.Conteudo); m != nil {
			ids = append(ids, m[1])
		}
	}
	links, err := linksDasTarefas(ctx, pool, tenant, ids)
	if err != nil {
		return err
	}
	for i := range ts {
		if m := tarefaDoFragmento.FindStringSubmatch(ts[i].Conteudo); m != nil {
			ts[i].LinkTarefa = links[m[1]]
		}
	}
	return nil
}
