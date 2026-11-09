package tarefa

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Linhas da consulta: a leitura das colunas que o montador pede e a TarefaNaLista enriquecida (spec 055-D).

// ItemDaConsulta é a TarefaNaLista com o que a 055-D acrescenta; os campos são só os pedidos nas colunas ou no cartão.
type ItemDaConsulta struct {
	ItemDaLista
	ListaID      string             `json:"listaId"`
	TarefaPaiID  string             `json:"tarefaPaiId,omitempty"`
	Responsaveis []Responsavel      `json:"responsaveis"`
	Tags         []TagTarefa        `json:"tags"`
	Inicio       *time.Time         `json:"inicio,omitempty"`
	PrazoComHora bool               `json:"prazoComHora"`
	Tipo         string             `json:"tipo"`
	TipoID       string             `json:"tipoId,omitempty"`
	Subtarefas   ContagemSubtarefas `json:"subtarefas"`
	Checklist    ContagemChecklist  `json:"checklist"`
	Ordem        string             `json:"ordem,omitempty"`
	Campos       []ValorCampo       `json:"campos"`
	// 055-D2
	EstimativaMin *int32    `json:"estimativaMin,omitempty"`
	Pontos        *int32    `json:"pontos,omitempty"`
	CriadaEm      time.Time `json:"criadaEm"`
	AtualizadaEm  time.Time `json:"atualizadaEm"`
	BloqueadaPor  []string  `json:"bloqueadaPor,omitzero"`
}

// colunasTarefa são as colunas de colunasConsulta, na mesma ordem.
type colunasTarefa struct {
	id, statusID, listaID, paiID, tipoID pgtype.UUID
	descricao, prioridade, tipo          string
	prazo, inicio                        pgtype.Timestamptz
	fatal, comHora                       bool
	ordem                                pgtype.Text
	estimativa, pontos                   pgtype.Int4
	criada, atualizada                   pgtype.Timestamptz
}

func (c *colunasTarefa) destinos() []any {
	return []any{&c.id, &c.descricao, &c.statusID, &c.prioridade, &c.prazo, &c.fatal, &c.listaID, &c.paiID, &c.inicio,
		&c.comHora, &c.tipo, &c.tipoID, &c.ordem, &c.estimativa, &c.pontos, &c.criada, &c.atualizada}
}

func (c *colunasTarefa) tarefa() ItemDaConsulta {
	return ItemDaConsulta{
		ItemDaLista: ItemDaLista{ID: c.id.String(), Descricao: c.descricao, StatusID: idOuVazio(c.statusID),
			Prioridade: c.prioridade, Prazo: instante(c.prazo), Fatal: c.fatal},
		ListaID: c.listaID.String(), TarefaPaiID: idOuVazio(c.paiID), Inicio: instante(c.inicio), PrazoComHora: c.comHora,
		Tipo: c.tipo, TipoID: idOuVazio(c.tipoID), Ordem: c.ordem.String,
		Responsaveis: []Responsavel{}, Tags: []TagTarefa{}, Campos: []ValorCampo{},
		EstimativaMin: minutos(c.estimativa), Pontos: minutos(c.pontos), CriadaEm: c.criada.Time, AtualizadaEm: c.atualizada.Time,
	}
}

// linhaConsulta é uma tarefa num grupo: a mesma tarefa vem em várias linhas quando cai em vários grupos.
type linhaConsulta struct {
	tarefa ItemDaConsulta
	grupo  GrupoConsulta
}

// lerLinhas roda a consulta da página e lê cada tarefa com a chave, o rótulo, a cor, o limite e o total do grupo.
func lerLinhas(ctx context.Context, tx pgx.Tx, sql string, args []any) ([]linhaConsulta, error) {
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("consulta das tarefas: %w", err)
	}
	var (
		c      colunasTarefa
		g      GrupoConsulta
		cor    pgtype.Text
		limite pgtype.Int4
		out    []linhaConsulta
	)
	scans := append(c.destinos(), &g.Chave, &g.Rotulo, &cor, &limite, &g.Total)
	_, err = pgx.ForEachRow(rows, scans, func() error {
		l := linhaConsulta{tarefa: c.tarefa(), grupo: g}
		l.grupo.Cor, l.grupo.LimiteAndamento = cor.String, minutos(limite)
		out = append(out, l)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("ler tarefas da consulta: %w", err)
	}
	return out, nil
}

// lerFilhas lê as subtarefas diretas das pais da página (modo expandidas).
func lerFilhas(ctx context.Context, tx pgx.Tx, sql string, args []any) ([]ItemDaConsulta, error) {
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("subtarefas da consulta: %w", err)
	}
	var (
		c   colunasTarefa
		out []ItemDaConsulta
	)
	_, err = pgx.ForEachRow(rows, c.destinos(), func() error {
		out = append(out, c.tarefa())
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("ler subtarefas da consulta: %w", err)
	}
	return out, nil
}
