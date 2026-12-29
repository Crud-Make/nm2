package main

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Ligação do acervo com as tarefas importadas do ClickUp (spec 091, item 6): o mapa importacoes_mapa (módulo tarefa,
// 0138) leva o ID do ClickUp ao id da tarefa no NM. Leitura cruzada só leitura, como comLinksDoDrive.

// linkDaTarefa é a tela de tarefas com a tarefa aberta (web/src/app/rotas-do-juridico.tsx, ?aberto=<id>).
func linkDaTarefa(id string) string { return "/tarefas?aberto=" + id }

// linksDasTarefas devolve, para cada ID do ClickUp que virou tarefa no NM e ainda existe, o link da tarefa que quem
// pede vê (055-A1).
func linksDasTarefas(ctx context.Context, pool *pgxpool.Pool, quem sessao.Identidade, ids []string) (map[string]string, error) {
	ts, err := tarefasImportadas(ctx, pool, quem.TenantID, ids)
	if err != nil {
		return nil, fmt.Errorf("links das tarefas: %w", err)
	}
	links := make(map[string]string, len(ts))
	for externo, t := range ts {
		var id pgtype.UUID
		if err := id.Scan(t.ID); err != nil {
			return nil, fmt.Errorf("links das tarefas: %w", err)
		}
		err := tarefa.ConferirVisivel(ctx, pool, quem, id)
		if errors.Is(err, tarefa.ErrNaoEncontrada) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("links das tarefas: %w", err)
		}
		links[externo] = t.Link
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

// validarFragmentos monta a validar_fragmentos do Caco (spec 091): o mesmo relatório da GET /v1/conhecimento/validacao,
// com duplicidades e títulos; como a rota, só da direção (marca ComDirecao no ctx), porque nomeia fontes de toda área.
func validarFragmentos(pool *pgxpool.Pool, base *conhecimento.Servico) acervo.ValidarBase {
	return func(ctx context.Context, tenant pgtype.UUID, arquivo string) (any, error) {
		if !conhecimento.DaDirecao(ctx) {
			return "Sem acesso: a validação do acervo inteiro é só da direção.", nil
		}
		return relatorioDeValidacao(ctx, pool, base, tenant, arquivo)
	}
}

// tarefaDoFragmento lê o ID do cabeçalho "[Tarefa <id>]" que a indexação põe em cada fragmento (spec 091, item 3).
var tarefaDoFragmento = regexp.MustCompile(`^\[Tarefa ([A-Za-z0-9_-]+)\]`)

// comLinksDasTarefas põe nos trechos o link da tarefa importada no NM (spec 091, item 6); uma consulta por resposta.
func comLinksDasTarefas(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, ts []acervo.Trecho) error {
	ids := make([]string, 0, len(ts))
	for _, t := range ts {
		if m := tarefaDoFragmento.FindStringSubmatch(t.Conteudo); m != nil {
			ids = append(ids, m[1])
		}
	}
	links, err := linksDasTarefas(ctx, pool, leitorDe(ctx, tenant), ids)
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
