package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Consulta estruturada de uma tarefa do ClickUp pelo ID (spec 091, 3ª rodada, item 3): filtro exato no PostgreSQL, sem
// embedding. A tarefa importada no NM (tabelas do módulo tarefa) dá os dados estruturados e o acervo (trechos com o
// tarefa_id, módulo conhecimento) o texto do export. Leitura cruzada só leitura, como linksDasTarefas.

const (
	maxItensDaTarefa = 200    // comentários, anexos e mudanças do histórico: os mais recentes
	cotaPorParte     = 60_000 // caracteres de texto de cada parte para o modelo (~15 mil tokens); o resto é contado
)

// avisoHistoricoClickUp: o importador grava só o status atual e o histórico da própria importação
// (tarefa/clicknm_importar_tarefas.go:131), sem chamar time_in_status.
const avisoHistoricoClickUp = "histórico de status do ClickUp não importado: o NM tem só o status atual e o histórico gravado no próprio NM"

// tarefaPorID é o registro único da tarefa pedida: o que o NM tem dela e o texto do acervo, cada parte com a origem.
type tarefaPorID struct {
	ID          string          `json:"id"`
	LinkClickUp string          `json:"linkClickUp"`
	NoNM        []tarefaNoNM    `json:"noNM,omitempty"`
	NoAcervo    []textoNoAcervo `json:"noAcervo,omitempty"`
	Avisos      []string        `json:"avisos"`
}

// tarefaNoNM é a tarefa importada no NM (0075, 0125, 0135); todo texto mascarado, o que passa da cota é contado.
type tarefaNoNM struct {
	Origem                    string           `json:"origem"`
	Link                      string           `json:"link"`
	Titulo                    string           `json:"titulo"`
	Status                    string           `json:"status"`
	Prioridade                string           `json:"prioridade"`
	Prazo                     *time.Time       `json:"prazo,omitempty"`
	Espaco                    string           `json:"espaco,omitempty"`
	Pasta                     string           `json:"pasta,omitempty"`
	Lista                     string           `json:"lista,omitempty"`
	Responsaveis              []string         `json:"responsaveis"`
	Descricao                 string           `json:"descricao,omitempty"`
	DescricaoCaracteresDeFora int              `json:"descricaoCaracteresDeFora,omitempty"`
	Comentarios               []comentarioNoNM `json:"comentarios"`
	ComentariosAntigosDeFora  int              `json:"comentariosAntigosDeFora,omitempty"`
	Anexos                    []anexoNoNM      `json:"anexos"`
	AnexosAntigosDeFora       int              `json:"anexosAntigosDeFora,omitempty"`
	Historico                 []mudancaNoNM    `json:"historico"`
	HistoricoAntigoDeFora     int              `json:"historicoAntigoDeFora,omitempty"`
	id                        pgtype.UUID
}

// verTarefaClickUp monta a ver_tarefa_clickup do Caco.
func verTarefaClickUp(pool *pgxpool.Pool) acervo.TarefaPorIDBase {
	return func(ctx context.Context, quem sessao.Identidade, id string) (any, error) {
		return lerTarefaPorID(ctx, pool, quem, id)
	}
}

// lerTarefaPorID junta a tarefa do NM e o texto do acervo; sem nenhum dos dois, acervo.ErrTarefaNaoEncontrada. O
// registro lido do texto pelo LerClickUp só entra quando o NM não tem a tarefa: os dados estruturados vêm do NM.
func lerTarefaPorID(ctx context.Context, pool *pgxpool.Pool, quem sessao.Identidade, id string) (tarefaPorID, error) {
	tenant := quem.TenantID
	nm, err := tarefasNoNM(ctx, pool, quem, id)
	if err != nil {
		return tarefaPorID{}, err
	}
	textos, err := textosNoAcervo(ctx, pool, tenant, id, len(nm) == 0)
	if err != nil {
		return tarefaPorID{}, err
	}
	if len(nm) == 0 && len(textos) == 0 {
		return tarefaPorID{}, tarefaEscondida(ctx, pool, tenant, id)
	}
	r := tarefaPorID{ID: id, LinkClickUp: "https://app.clickup.com/t/" + id, NoNM: nm, NoAcervo: textos, Avisos: []string{avisoHistoricoClickUp}}
	if len(nm) > 1 {
		r.Avisos = append(r.Avisos, fmt.Sprintf("a tarefa está %d vezes no NM: importada pelo ClickNM e pela pasta do cliente", len(nm)))
	}
	return r, nil
}

// origensNoNM são os dois caminhos que gravam a tarefa do ClickUp no NM, na ordem da consulta.
var origensNoNM = map[int]string{
	1: "tarefa importada do ClickUp no NM (importacoes_mapa → tarefas)",
	2: "tarefa importada do Markdown do ClickUp na pasta do cliente (sem mapa; autor e data dos comentários são os da importação)",
}

// sqlTarefasNoNM acha a tarefa pelo ID do ClickUp: pelo mapa da importação do ClickNM (0138:44) e pela importação do
// Markdown na pasta do cliente, que grava chave_origem 'clickup:<id>' sem mapa (controladoria/importar_clickup.go:94).
const sqlTarefasNoNM = `WITH alvo AS (
		SELECT m.id_interno AS id, 1 AS caminho FROM importacoes_mapa m
		WHERE m.tenant_id = $1 AND m.fonte = 'clickup' AND m.tipo = 'tarefa' AND m.id_externo = $2
		UNION ALL
		SELECT t.id, 2 FROM tarefas t WHERE t.tenant_id = $1 AND t.origem = 'importacao' AND t.chave_origem = 'clickup:' || $2)
	SELECT t.id, a.caminho, t.descricao, coalesce(s.nome, t.status), t.prioridade, t.prazo, coalesce(e.nome, ''),
		coalesce(p.nome, ''), coalesce(l.nome, ''), t.descricao_rica,
		ARRAY(SELECT u.nome FROM tarefas_responsaveis r JOIN usuarios u ON u.tenant_id = r.tenant_id AND u.id = r.usuario_id
			WHERE r.tenant_id = t.tenant_id AND r.tarefa_id = t.id ORDER BY u.nome)
	FROM alvo a
	JOIN tarefas t ON t.tenant_id = $1 AND t.id = a.id
	LEFT JOIN status_tarefa s ON s.tenant_id = t.tenant_id AND s.id = t.status_id
	LEFT JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
	LEFT JOIN pastas p ON p.tenant_id = l.tenant_id AND p.id = l.pasta_id
	LEFT JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
	ORDER BY a.caminho`

// tarefasNoNM lê a tarefa (as duas, se entrou pelos dois caminhos) com comentários, anexos e histórico; a de espaço
// privado que quem pede não vê fica de fora, como se não existisse.
func tarefasNoNM(ctx context.Context, pool *pgxpool.Pool, quem sessao.Identidade, id string) ([]tarefaNoNM, error) {
	rows, err := pool.Query(ctx, sqlTarefasNoNM, quem.TenantID, id)
	if err != nil {
		return nil, fmt.Errorf("tarefa no NM: %w", err)
	}
	var ts []tarefaNoNM
	for rows.Next() {
		var t tarefaNoNM
		var caminho int
		var rica []byte
		if err := rows.Scan(&t.id, &caminho, &t.Titulo, &t.Status, &t.Prioridade, &t.Prazo, &t.Espaco, &t.Pasta, &t.Lista,
			&rica, &t.Responsaveis); err != nil {
			rows.Close()
			return nil, fmt.Errorf("tarefa no NM: %w", err)
		}
		t.Origem, t.Descricao = origensNoNM[caminho], textoDaDescricao(rica)
		ts = append(ts, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("tarefa no NM: %w", err)
	}
	var visiveis []tarefaNoNM
	for _, t := range ts {
		err := tarefa.ConferirVisivel(ctx, pool, quem, t.id)
		if errors.Is(err, tarefa.ErrNaoEncontrada) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("tarefa no NM: %w", err)
		}
		if err := completarTarefaNoNM(ctx, pool, quem.TenantID, &t); err != nil {
			return nil, err
		}
		visiveis = append(visiveis, t)
	}
	return visiveis, nil
}

// completarTarefaNoNM mascara o texto e põe o link, os comentários, os anexos e o histórico, nessa prioridade na cota.
func completarTarefaNoNM(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, t *tarefaNoNM) error {
	m := conhecimento.MascararCredenciais
	t.Link = linkDaTarefa(t.id.String())
	t.Titulo, t.Status, t.Espaco, t.Pasta, t.Lista = m(t.Titulo), m(t.Status), m(t.Espaco), m(t.Pasta), m(t.Lista)
	cota := cotaDeTexto{resta: cotaPorParte}
	t.Descricao, t.DescricaoCaracteresDeFora = cota.caber(m(t.Descricao))
	var err error
	if t.Comentarios, t.ComentariosAntigosDeFora, err = maisRecentes(ctx, pool, sqlComentariosNoNM, tenant, t.id, &cota, lerComentario); err != nil {
		return err
	}
	if t.Anexos, t.AnexosAntigosDeFora, err = maisRecentes(ctx, pool, sqlAnexosNoNM, tenant, t.id, &cota, lerAnexo); err != nil {
		return err
	}
	t.Historico, t.HistoricoAntigoDeFora, err = maisRecentes(ctx, pool, sqlHistoricoNoNM, tenant, t.id, &cota, lerMudanca)
	return err
}

// textoDaDescricao lê descricao_rica: os blocos da 055-B ({"blocos":[{"texto":...}]}) ou um texto JSON; outro formato
// fica sem descrição.
func textoDaDescricao(rica []byte) string {
	var s string
	if json.Unmarshal(rica, &s) == nil {
		return s
	}
	var d struct{ Blocos []struct{ Texto string } }
	if json.Unmarshal(rica, &d) != nil {
		return ""
	}
	textos := make([]string, 0, len(d.Blocos))
	for _, b := range d.Blocos {
		textos = append(textos, b.Texto)
	}
	return strings.Join(textos, "\n")
}

// cotaDeTexto é o teto de caracteres de uma parte da resposta: o modelo tem contexto finito e nada sai cortado em
// silêncio (quem usa conta o que ficou de fora).
type cotaDeTexto struct{ resta int }

// cabe desconta o texto se ele cabe inteiro.
func (c *cotaDeTexto) cabe(s string) bool {
	n := utf8.RuneCountInString(s)
	if n > c.resta {
		return false
	}
	c.resta -= n
	return true
}

// caber devolve o começo do texto que cabe e quantos caracteres ficaram de fora.
func (c *cotaDeTexto) caber(s string) (string, int) {
	if c.cabe(s) {
		return s, 0
	}
	r := []rune(s)
	cabe := c.resta
	c.resta = 0
	return string(r[:cabe]), len(r) - cabe
}
