package importada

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
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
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
	n, err := db.New(pool).ContarTarefasDoAcervo(ctx, tenant)
	if err != nil {
		return 0, 0, fmt.Errorf("tarefas do acervo: %w", err)
	}
	return int(n.Ligadas), int(n.Soltas), nil
}

// Auditoria é a auditoria da base mais a conta das tarefas ligadas ao NM.
type Auditoria struct {
	conhecimento.Auditoria
	TarefasNoNM     int `json:"tarefasLigadasAoNM"`
	TarefasForaDoNM int `json:"tarefasSemTarefaNoNM"`
}

// Auditar é a auditar_acervo do Caco.
func Auditar(ctx context.Context, pool *pgxpool.Pool, base *conhecimento.Servico, tenant pgtype.UUID) (Auditoria, error) {
	a, err := base.Auditar(ctx, tenant)
	if err != nil {
		return Auditoria{}, err
	}
	r := Auditoria{Auditoria: a}
	r.TarefasNoNM, r.TarefasForaDoNM, err = tarefasDoAcervo(ctx, pool, tenant)
	return r, err
}

// ValidarFragmentos é a validar_fragmentos do Caco (spec 091): o mesmo relatório da GET /v1/conhecimento/validacao, com
// duplicidades e títulos; como a rota, só da direção (marca ComDirecao no ctx), porque nomeia fontes de toda área.
func ValidarFragmentos(ctx context.Context, pool *pgxpool.Pool, base *conhecimento.Servico, tenant pgtype.UUID, arquivo string) (any, error) {
	if !conhecimento.DaDirecao(ctx) {
		return "Sem acesso: a validação do acervo inteiro é só da direção.", nil
	}
	return Validar(ctx, pool, base, tenant, arquivo)
}

// tarefaDoFragmento lê o ID do cabeçalho "[Tarefa <id>]" que a indexação põe em cada fragmento (spec 091, item 3).
var tarefaDoFragmento = regexp.MustCompile(`^\[Tarefa ([A-Za-z0-9_-]+)\]`)

// LigarTrechos põe nos trechos o link da tarefa importada no NM que quem pede vê (spec 091, item 6); uma consulta por resposta.
func LigarTrechos(ctx context.Context, pool *pgxpool.Pool, quem sessao.Identidade, ts []acervo.Trecho) error {
	ids := make([]string, 0, len(ts))
	for _, t := range ts {
		if m := tarefaDoFragmento.FindStringSubmatch(t.Conteudo); m != nil {
			ids = append(ids, m[1])
		}
	}
	links, err := linksDasTarefas(ctx, pool, quem, ids)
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
