// Package importada lê a tarefa importada do ClickUp pelo ID dela e a cruza com o acervo (spec 091): o texto, os links e os
// títulos. É pacote à parte porque o conhecimento já depende do tarefa.
package importada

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

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Consulta estruturada de uma tarefa do ClickUp pelo ID (spec 091, 3ª rodada, item 3): filtro exato no PostgreSQL, sem
// embedding. A tarefa importada no NM (tabelas do módulo tarefa) dá os dados estruturados e o acervo (trechos com o
// tarefa_id, módulo conhecimento) o texto do export. Leitura cruzada só leitura, como linksDasTarefas.

const (
	maxItensDaTarefa = 200    // comentários, anexos e mudanças do histórico: os mais recentes
	cotaPorParte     = 60_000 // caracteres de texto de cada parte para o modelo (~15 mil tokens); o resto é contado
)

// avisoHistoricoClickUp sai só quando a tarefa não tem nenhuma passagem de status importada: o ClickUp não a entregou
// (recurso "Total time in Status" desligado) ou a tarefa foi importada antes da spec 102, cenário 14.
const avisoHistoricoClickUp = "a tarefa não tem nenhuma passagem de status importada do ClickUp: o NM tem só o status atual e o histórico gravado no próprio NM"

// PorID é o registro único da tarefa pedida: o que o NM tem dela e o texto do acervo, cada parte com a origem.
type PorID struct {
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

// Ler junta a tarefa do NM e o texto do acervo; sem nenhum dos dois, acervo.ErrTarefaNaoEncontrada. O
// registro lido do texto pelo LerClickUp só entra quando o NM não tem a tarefa: os dados estruturados vêm do NM.
func Ler(ctx context.Context, pool *pgxpool.Pool, quem sessao.Identidade, id string) (PorID, error) {
	tenant := quem.TenantID
	nm, err := tarefasNoNM(ctx, pool, quem, id)
	if err != nil {
		return PorID{}, err
	}
	textos, err := textosNoAcervo(ctx, pool, tenant, id, len(nm) == 0)
	if err != nil {
		return PorID{}, err
	}
	if len(nm) == 0 && len(textos) == 0 {
		return PorID{}, tarefaEscondida(ctx, pool, tenant, id)
	}
	r := PorID{ID: id, LinkClickUp: "https://app.clickup.com/t/" + id, NoNM: nm, NoAcervo: textos, Avisos: []string{}}
	tem, err := temPassagem(ctx, pool, tenant, nm)
	if err != nil {
		return PorID{}, err
	}
	if !tem {
		r.Avisos = append(r.Avisos, avisoHistoricoClickUp)
	}
	if len(nm) > 1 {
		r.Avisos = append(r.Avisos, fmt.Sprintf("a tarefa está %d vezes no NM: importada pelo ClickNM e pela pasta do cliente", len(nm)))
	}
	return r, nil
}

func temPassagem(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, ts []tarefaNoNM) (bool, error) {
	ids := make([]pgtype.UUID, len(ts))
	for i, t := range ts {
		ids[i] = t.id
	}
	tem, err := db.New(pool).TemPassagemImportada(ctx, db.TemPassagemImportadaParams{TenantID: tenant, Tarefas: ids})
	if err != nil {
		return false, fmt.Errorf("histórico de status da tarefa: %w", err)
	}
	return tem, nil
}

// origensNoNM são os dois caminhos que gravam a tarefa do ClickUp no NM, na ordem da consulta.
var origensNoNM = map[int32]string{
	1: "tarefa importada do ClickUp no NM (importacoes_mapa → tarefas)",
	2: "tarefa importada do Markdown do ClickUp na pasta do cliente (sem mapa; autor e data dos comentários são os da importação)",
}

// tarefasNoNM lê a tarefa (as duas, se entrou pelos dois caminhos) com comentários, anexos e histórico; a de espaço
// privado que quem pede não vê fica de fora, como se não existisse.
func tarefasNoNM(ctx context.Context, pool *pgxpool.Pool, quem sessao.Identidade, id string) ([]tarefaNoNM, error) {
	linhas, err := db.New(pool).TarefasImportadasPorID(ctx, db.TarefasImportadasPorIDParams{TenantID: quem.TenantID, IDExterno: id})
	if err != nil {
		return nil, fmt.Errorf("tarefa no NM: %w", err)
	}
	var visiveis []tarefaNoNM
	for _, l := range linhas {
		err := tarefa.ConferirVisivel(ctx, pool, quem, l.ID)
		if errors.Is(err, tarefa.ErrNaoEncontrada) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("tarefa no NM: %w", err)
		}
		t := tarefaNoNM{Origem: origensNoNM[l.Caminho], Titulo: l.Titulo, Status: l.Status, Prioridade: l.Prioridade,
			Prazo: tarefa.Instante(l.Prazo), Espaco: l.Espaco, Pasta: l.Pasta, Lista: l.Lista, Responsaveis: l.Responsaveis,
			Descricao: textoDaDescricao(l.DescricaoRica), id: l.ID}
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
	return lerItens(ctx, db.New(pool), tenant, t, &cota)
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
