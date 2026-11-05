package tarefa

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// ItemDaLista é a tarefa como aparece na lista do ClickNM (contrato TarefaNaLista).
type ItemDaLista struct {
	ID          string       `json:"id"`
	Descricao   string       `json:"descricao"`
	StatusID    string       `json:"statusId"`
	Responsavel *Responsavel `json:"responsavel,omitempty"`
	Prioridade  string       `json:"prioridade"`
	Prazo       *time.Time   `json:"prazo,omitempty"`
	Fatal       bool         `json:"fatal"`
}

// MudarLugar põe a tarefa num status (e numa lista, se dada): o status tem que valer na lista de destino (422).
func MudarLugar(ctx context.Context, b Transacional, quem sessao.Identidade, id, statusID, listaID pgtype.UUID) (ItemDaLista, error) {
	return mudarLugar(ctx, b, quem, id, statusID, listaID)
}

// MudarLugarPeloAgente é o mudar_status_tarefa do agente: só tarefa de origem agente (a de pessoa é ErrNaoDoAgente).
func MudarLugarPeloAgente(ctx context.Context, b Transacional, tenant, id, statusID, listaID pgtype.UUID) (ItemDaLista, error) {
	t, err := Ver(ctx, b, tenant, id)
	if err != nil {
		return ItemDaLista{}, err
	}
	if !origensDeAgente[t.Origem] {
		return ItemDaLista{}, ErrNaoDoAgente
	}
	return mudarLugar(ctx, b, identidadeDoAgente(tenant), id, statusID, listaID)
}

func mudarLugar(ctx context.Context, b Transacional, quem sessao.Identidade, id, statusID, listaID pgtype.UUID) (ItemDaLista, error) {
	var statusFinal pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		statusFinal, err = lugarNaTransacao(ctx, tx, quem, id, statusID, listaID)
		return err
	})
	if err != nil {
		return ItemDaLista{}, err
	}
	t, err := Ver(ctx, b, quem.TenantID, id)
	if err != nil {
		return ItemDaLista{}, err
	}
	fatal := t.Status != "concluida" && t.Prazo != nil && !t.Prazo.After(time.Now().Add(48*time.Hour))
	return ItemDaLista{ID: t.ID, Descricao: t.Descricao, StatusID: statusFinal.String(), Responsavel: t.Responsavel,
		Prioridade: t.Prioridade, Prazo: t.Prazo, Fatal: fatal}, nil
}

func lugarNaTransacao(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, id, statusID, listaID pgtype.UUID) (pgtype.UUID, error) {
	q := db.New(tx)
	// a árvore antes da linha: o destino conferido não perde o status nem troca de dono até o commit
	if err := travarArvore(ctx, q, quem.TenantID); err != nil {
		return pgtype.UUID{}, err
	}
	atual, err := travarTarefa(ctx, q, quem.TenantID, id)
	if err != nil {
		return pgtype.UUID{}, err
	}
	// a origem tem a mesma regra do destino: tarefa em lista privada que a pessoa não vê é 404 (não sai do privado)
	if atual.ListaID.Valid {
		if _, err := carregarNo(ctx, q, quem, noLista, atual.ListaID); err != nil {
			return pgtype.UUID{}, err
		}
	}
	if !listaID.Valid {
		listaID = atual.ListaID
	}
	lista, err := conferirDestino(ctx, q, quem, listaID, statusID)
	if err != nil {
		return statusID, err
	}
	return statusID, gravarLugar(ctx, tx, quem, atual, listaID, statusID, lista.espacoID)
}

func travarTarefa(ctx context.Context, q *db.Queries, tenant, id pgtype.UUID) (db.TravarLugarTarefaRow, error) {
	atual, err := q.TravarLugarTarefa(ctx, db.TravarLugarTarefaParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return atual, ErrNaoEncontrada
	}
	if err != nil {
		return atual, fmt.Errorf("travar tarefa: %w", err)
	}
	return atual, nil
}

// gravarLugar grava lista e status já conferidos, publica os eventos e avisa a tela; o mesmo lugar não faz nada.
func gravarLugar(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, atual db.TravarLugarTarefaRow, listaID, statusID, espacoID pgtype.UUID) error {
	if atual.ListaID == listaID && atual.StatusID == statusID {
		return nil
	}
	q := db.New(tx)
	novo, err := q.GravarLugarTarefa(ctx, db.GravarLugarTarefaParams{ListaID: listaID, UsuarioID: quem.UsuarioID, TenantID: quem.TenantID, ID: atual.ID, StatusID: statusID})
	if err != nil {
		return fmt.Errorf("gravar lugar: %w", err)
	}
	if err := publicarLugar(ctx, tx, quem, atual, novo); err != nil {
		return err
	}
	return avisarClickNM(ctx, q, quem.TenantID, espacoID, listaID)
}

// conferirDestino lê a lista (privada que a pessoa não vê = 404) e exige que o status valha nela (422).
func conferirDestino(ctx context.Context, q *db.Queries, quem sessao.Identidade, listaID, statusID pgtype.UUID) (noStatus, error) {
	if !listaID.Valid {
		return noStatus{}, regra422(tituloStatusNaLista)
	}
	lista, err := carregarNo(ctx, q, quem, noLista, listaID)
	if err != nil {
		return noStatus{}, err
	}
	vigor, err := q.StatusEmVigorDaLista(ctx, db.StatusEmVigorDaListaParams{TenantID: quem.TenantID, ListaID: listaID})
	if err != nil {
		return noStatus{}, fmt.Errorf("status em vigor: %w", err)
	}
	for _, s := range vigor {
		if s.ID == statusID {
			return lista, nil
		}
	}
	return noStatus{}, regra422(tituloStatusNaLista)
}

// publicarLugar publica status_mudou, movida (se trocou de lista) e concluida (se entrou no fechado), na transação.
func publicarLugar(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, atual db.TravarLugarTarefaRow, novo db.GravarLugarTarefaRow) error {
	instante := time.Now().UTC().Format(time.RFC3339Nano)
	id := novo.ID.String()
	evs := []eventos.Evento{}
	if atual.StatusID != novo.StatusID {
		d := eventos.Dados{"tarefaId": id, "grupo": novo.Grupo}.ComID("listaId", novo.ListaID).
			ComID("deStatusId", atual.StatusID).ComID("paraStatusId", novo.StatusID)
		evs = append(evs, eventos.Evento{Nome: EventoStatusMudou, Chave: id + "|status|" + instante, Dados: d})
	}
	if atual.ListaID != novo.ListaID {
		d := eventos.Dados{"tarefaId": id}.ComID("deListaId", atual.ListaID).ComID("paraListaId", novo.ListaID)
		evs = append(evs, eventos.Evento{Nome: EventoMovida, Chave: id + "|lista|" + instante, Dados: d})
	}
	if novo.Status == "concluida" && atual.Status != "concluida" {
		d := eventos.Dados{"tarefaId": id}.ComID("concluidaPorId", quem.UsuarioID)
		evs = append(evs, eventos.Evento{Nome: EventoConcluida, Chave: id + "|" + instante, Dados: d})
	}
	for _, e := range evs {
		if err := eventos.Publicar(ctx, tx, quem.TenantID, e); err != nil {
			return fmt.Errorf("publicar %s: %w", e.Nome, err)
		}
	}
	return nil
}
