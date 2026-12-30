package tarefa

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// DoMapa é a tarefa interna de um ID do ClickUp, o espaço onde ela está hoje e o cliente (inválido = sem).
type DoMapa struct{ TarefaID, EspacoID, ClienteID pgtype.UUID }

// TarefasDoMapa devolve, por ID do ClickUp com par no mapa e tarefa viva no tenant, a tarefa, o espaço e o cliente
// (spec 094). ID sem par ou tarefa apagada não volta.
func TarefasDoMapa(ctx context.Context, b Banco, tenant pgtype.UUID, ids []string) (map[string]DoMapa, error) {
	linhas, err := db.New(b).TarefasDoMapaClickUp(ctx, db.TarefasDoMapaClickUpParams{TenantID: tenant, Ids: ids})
	if err != nil {
		return nil, fmt.Errorf("tarefas do mapa: %w", err)
	}
	out := make(map[string]DoMapa, len(linhas))
	for _, l := range linhas {
		out[l.IDExterno] = DoMapa{TarefaID: l.TarefaID, EspacoID: l.EspacoID, ClienteID: l.ClienteID}
	}
	return out, nil
}

// IDsClickUpDosClientes são os IDs do ClickUp das tarefas que no NM estão ligadas a esses clientes.
func IDsClickUpDosClientes(ctx context.Context, b Banco, tenant pgtype.UUID, clientes []pgtype.UUID) ([]string, error) {
	ids, err := db.New(b).IDsClickUpDosClientes(ctx, db.IDsClickUpDosClientesParams{TenantID: tenant, Clientes: clientes})
	if err != nil {
		return nil, fmt.Errorf("ids do clickup dos clientes: %w", err)
	}
	return ids, nil
}

// EspacosVisiveis são os espaços que a pessoa vê agora, lidos do banco a cada chamada: a mesma regra do ClickNM
// (não privado, membro, ou admin e gestor).
func EspacosVisiveis(ctx context.Context, b Banco, quem sessao.Identidade) ([]pgtype.UUID, error) {
	ids, err := db.New(b).EspacosVisiveisDoUsuario(ctx, db.EspacosVisiveisDoUsuarioParams{
		TenantID: quem.TenantID, VePrivados: PodeVerPrivado(quem.Papel), UsuarioID: quem.UsuarioID})
	if err != nil {
		return nil, fmt.Errorf("espaços visíveis: %w", err)
	}
	return ids, nil
}

// Atual é uma tarefa de hoje vinda do ClickUp, como a base atual da consulta estruturada a lê.
type Atual struct {
	IDExterno, Titulo, Espaco, Pasta, Lista, Status, Prioridade string
	Responsaveis                                                []string
	Prazo                                                       *time.Time
	TarefaID                                                    pgtype.UUID
	AtualizadaEm                                                time.Time
	ClienteID                                                   pgtype.UUID // nulo: tarefa sem cliente
}

// TarefasAtuais devolve as tarefas vindas do ClickUp que a pessoa vê hoje, pela regra do espaço privado.
func TarefasAtuais(ctx context.Context, b Banco, quem sessao.Identidade) ([]Atual, error) {
	linhas, err := db.New(b).TarefasAtuaisDoClickUp(ctx, db.TarefasAtuaisDoClickUpParams{
		TenantID: quem.TenantID, VePrivados: PodeVerPrivado(quem.Papel), UsuarioID: quem.UsuarioID})
	if err != nil {
		return nil, fmt.Errorf("tarefas atuais do ClickUp: %w", err)
	}
	out := make([]Atual, 0, len(linhas))
	for _, l := range linhas {
		t := Atual{IDExterno: l.IDExterno, Titulo: l.Titulo, Espaco: l.Espaco, Pasta: l.Pasta, Lista: l.Lista,
			Status: l.Status, Prioridade: l.Prioridade, Responsaveis: l.Responsaveis, TarefaID: l.TarefaID,
			AtualizadaEm: l.AtualizadaEm.Time, ClienteID: l.ClienteID}
		if l.Prazo.Valid {
			t.Prazo = &l.Prazo.Time
		}
		out = append(out, t)
	}
	return out, nil
}

// SituacaoImportacao é como um ID do ClickUp está hoje no NM, para a reconciliação.
type SituacaoImportacao struct {
	NoMapa, TarefaExiste, Arquivada bool
	FalhaRegistrada                 string
	Titulo, Status, Lista           string
}

// SituacaoNaImportacao diz, por ID, se está no mapa, se a tarefa existe ou está arquivada, a falha registrada na
// importação e título, status e lista de hoje. ids nil: todos os IDs do mapa e os que falharam (fora_do_historico).
func SituacaoNaImportacao(ctx context.Context, b Banco, tenant pgtype.UUID, ids []string) (map[string]SituacaoImportacao, error) {
	linhas, err := db.New(b).SituacaoNaImportacao(ctx, db.SituacaoNaImportacaoParams{TenantID: tenant, Ids: ids})
	if err != nil {
		return nil, fmt.Errorf("situação na importação: %w", err)
	}
	out := make(map[string]SituacaoImportacao, len(linhas))
	for _, l := range linhas {
		out[l.IDExterno] = SituacaoImportacao{NoMapa: l.NoMapa, TarefaExiste: l.TarefaExiste, Arquivada: l.Arquivada,
			FalhaRegistrada: l.FalhaRegistrada, Titulo: l.Titulo, Status: l.Status, Lista: l.Lista}
	}
	return out, nil
}
