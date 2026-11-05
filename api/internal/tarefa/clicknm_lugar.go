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

// NoLugar é a tarefa como aparece na lista do ClickNM (contrato TarefaNaLista).
type NoLugar struct {
	ID          string       `json:"id"`
	Descricao   string       `json:"descricao"`
	StatusID    string       `json:"statusId"`
	Responsavel *Responsavel `json:"responsavel,omitempty"`
	Prioridade  string       `json:"prioridade"`
	Prazo       *time.Time   `json:"prazo,omitempty"`
	Fatal       bool         `json:"fatal"`
}

// MudarLugar põe a tarefa num status (e numa lista, se dada): o status tem que valer na lista de destino (422).
func MudarLugar(ctx context.Context, b Transacional, quem sessao.Identidade, id, statusID, listaID pgtype.UUID) (NoLugar, error) {
	return mudarLugar(ctx, b, leitorDa(quem), id, statusID, listaID)
}

// MudarLugarPeloAgente é o mudar_status_tarefa do agente: só tarefa de origem agente (a de pessoa é ErrNaoDoAgente).
func MudarLugarPeloAgente(ctx context.Context, b Transacional, tenant, id, statusID, listaID pgtype.UUID) (NoLugar, error) {
	t, err := Ver(ctx, b, tenant, id)
	if err != nil {
		return NoLugar{}, err
	}
	if !origensDeAgente[t.Origem] {
		return NoLugar{}, ErrNaoDoAgente
	}
	return mudarLugar(ctx, b, leitor{tenant: tenant, veTodos: true}, id, statusID, listaID)
}

func mudarLugar(ctx context.Context, b Transacional, l leitor, id, statusID, listaID pgtype.UUID) (NoLugar, error) {
	var statusFinal pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		statusFinal, err = lugarNaTransacao(ctx, tx, l, id, statusID, listaID)
		return err
	})
	if err != nil {
		return NoLugar{}, err
	}
	t, err := Ver(ctx, b, l.tenant, id)
	if err != nil {
		return NoLugar{}, err
	}
	fatal := t.Status != "concluida" && t.Prazo != nil && !t.Prazo.After(time.Now().Add(48*time.Hour))
	return NoLugar{ID: t.ID, Descricao: t.Descricao, StatusID: statusFinal.String(), Responsavel: t.Responsavel,
		Prioridade: t.Prioridade, Prazo: t.Prazo, Fatal: fatal}, nil
}

func lugarNaTransacao(ctx context.Context, tx pgx.Tx, l leitor, id, statusID, listaID pgtype.UUID) (pgtype.UUID, error) {
	q := db.New(tx)
	atual, err := q.TravarLugarTarefa(ctx, db.TravarLugarTarefaParams{TenantID: l.tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, ErrNaoEncontrada
	}
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("travar tarefa: %w", err)
	}
	if !listaID.Valid {
		listaID = atual.ListaID
	}
	lista, err := conferirDestino(ctx, q, l, listaID, statusID)
	if err != nil || (atual.ListaID == listaID && atual.StatusID == statusID) {
		return statusID, err
	}
	novo, err := q.GravarLugarTarefa(ctx, db.GravarLugarTarefaParams{ListaID: listaID, UsuarioID: l.usuario, TenantID: l.tenant, ID: id, StatusID: statusID})
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("gravar lugar: %w", err)
	}
	if err := publicarLugar(ctx, tx, l, atual, novo); err != nil {
		return pgtype.UUID{}, err
	}
	return statusID, avisar(ctx, q, l.tenant, lista.espacoID, listaID)
}

// conferirDestino lê a lista (privada que o leitor não vê = 404) e exige que o status valha nela (422).
func conferirDestino(ctx context.Context, q *db.Queries, l leitor, listaID, statusID pgtype.UUID) (noStatus, error) {
	if !listaID.Valid {
		return noStatus{}, &ErrRegraStatus{Titulo: tituloStatusNaLista}
	}
	lista, err := carregarNo(ctx, q, l, noLista, listaID)
	if err != nil {
		return noStatus{}, err
	}
	vigor, err := q.StatusEmVigorDaLista(ctx, db.StatusEmVigorDaListaParams{TenantID: l.tenant, ListaID: listaID})
	if err != nil {
		return noStatus{}, fmt.Errorf("status em vigor: %w", err)
	}
	for _, s := range vigor {
		if s.ID == statusID {
			return lista, nil
		}
	}
	return noStatus{}, &ErrRegraStatus{Titulo: tituloStatusNaLista}
}

// publicarLugar publica status_mudou, movida (se trocou de lista) e concluida (se entrou no fechado), na transação.
func publicarLugar(ctx context.Context, tx pgx.Tx, l leitor, atual db.TravarLugarTarefaRow, novo db.GravarLugarTarefaRow) error {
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
		d := eventos.Dados{"tarefaId": id}.ComID("concluidaPorId", l.usuario)
		evs = append(evs, eventos.Evento{Nome: EventoConcluida, Chave: id + "|" + instante, Dados: d})
	}
	for _, e := range evs {
		if err := eventos.Publicar(ctx, tx, l.tenant, e); err != nil {
			return fmt.Errorf("publicar %s: %w", e.Nome, err)
		}
	}
	return nil
}
