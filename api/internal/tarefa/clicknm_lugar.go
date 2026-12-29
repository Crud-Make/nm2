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
	Avisos      []string     `json:"avisos,omitempty"`
	ClienteID   pgtype.UUID  `json:"-"` // só a leitura da lista preenche, para o Caco dizer o cliente
}

// MudarLugar põe a tarefa num status (e numa lista, se dada): o status tem que valer na lista de destino (422).
func MudarLugar(ctx context.Context, b Transacional, quem sessao.Identidade, id, statusID, listaID pgtype.UUID) (ItemDaLista, error) {
	return mudarLugar(ctx, b, quem, id, statusID, listaID, nil)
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
	return mudarLugar(ctx, b, IdentidadeDoAgente(tenant), id, statusID, listaID, nil)
}

// mudarLugar grava o lugar (e a ordem manual, com posição) e devolve a tarefa como na lista, com os avisos de fechar.
func mudarLugar(ctx context.Context, b Transacional, quem sessao.Identidade, id, statusID, listaID pgtype.UUID, pos *Posicao) (ItemDaLista, error) {
	var avisos []string
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		avisos, err = lugarNaTransacao(ctx, tx, quem, id, statusID, listaID, pos)
		return err
	})
	if err != nil {
		return ItemDaLista{}, err
	}
	t, err := verComo(ctx, b, quem, id)
	if err != nil {
		return ItemDaLista{}, err
	}
	fatal := t.Status != "concluida" && t.Prazo != nil && !t.Prazo.After(time.Now().Add(48*time.Hour))
	return ItemDaLista{ID: t.ID, Descricao: t.Descricao, StatusID: statusID.String(), Responsavel: t.Responsavel,
		Prioridade: t.Prioridade, Prazo: t.Prazo, Fatal: fatal, Avisos: avisos}, nil
}

func lugarNaTransacao(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, id, statusID, listaID pgtype.UUID, pos *Posicao) ([]string, error) {
	antes, err := travarParaMudar(ctx, tx, quem, id)
	if err != nil {
		return nil, err
	}
	return lugarTravado(ctx, tx, quem, antes, statusID, listaID, pos)
}

// travarParaMudar trava a árvore e depois a linha, nessa ordem, e confere a origem; devolve a tarefa travada.
func travarParaMudar(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, id pgtype.UUID) (db.Tarefa, error) {
	q := db.New(tx)
	// a árvore antes da linha: o destino conferido não perde o status nem troca de dono até o commit
	if err := travarArvore(ctx, q, quem.TenantID); err != nil {
		return db.Tarefa{}, err
	}
	antes, err := travarLinha(ctx, tx, quem.TenantID, id)
	if err != nil {
		return db.Tarefa{}, err
	}
	// a origem tem a mesma regra do destino: tarefa em lista privada que a pessoa não vê é 404 (não sai do privado)
	if antes.ListaID.Valid {
		if _, err := CarregarNo(ctx, q, quem, NoLista, antes.ListaID); err != nil {
			return db.Tarefa{}, err
		}
	}
	return antes, nil
}

// lugarTravado grava o lugar novo da tarefa já travada por travarParaMudar.
func lugarTravado(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, antes db.Tarefa, statusID, listaID pgtype.UUID, pos *Posicao) ([]string, error) {
	q := db.New(tx)
	if !listaID.Valid {
		listaID = antes.ListaID
	}
	lista, err := ConferirDestino(ctx, q, quem, listaID, statusID)
	if err != nil {
		return nil, err
	}
	atual := db.TravarLugarTarefaRow{ID: antes.ID, ListaID: antes.ListaID, StatusID: antes.StatusID, Status: antes.Status}
	ordem, err := ordemNoLugar(ctx, q, quem.TenantID, atual, listaID, statusID, pos)
	if err != nil {
		return nil, err
	}
	if err := gravarLugar(ctx, tx, quem, atual, lugarNovo{listaID, statusID, lista.espacoID, ordem}); err != nil {
		return nil, err
	}
	return depoisDaEscrita(ctx, tx, quem, antes)
}

// depoisDaEscrita grava o histórico e, se a escrita fechou a tarefa, roda o aoFechar e devolve os avisos.
func depoisDaEscrita(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, antes db.Tarefa) ([]string, error) {
	if err := registrarEscrita(ctx, tx, quem, antes); err != nil {
		return nil, err
	}
	depois, err := travarLinha(ctx, tx, quem.TenantID, antes.ID)
	if err != nil || !fechou(antes.Status, depois.Status) {
		return nil, err
	}
	return aoFechar(ctx, tx, quem, antes.ID)
}

// ordemNoLugar: com posição, entre os vizinhos do status de destino (422 se a referência não é irmã); sem posição,
// no fim quando muda de lugar; no mesmo lugar sem posição, não mexe.
func ordemNoLugar(ctx context.Context, q *db.Queries, tenant pgtype.UUID, atual db.TravarLugarTarefaRow, lista, status pgtype.UUID, pos *Posicao) (pgtype.Text, error) {
	var ordem string
	var err error
	switch {
	case pos != nil:
		ref, errRef := pos.referencia()
		if errRef != nil {
			return pgtype.Text{}, errRef
		}
		v, errV := q.VizinhosTarefa(ctx, db.VizinhosTarefaParams{TenantID: tenant, ListaID: lista, StatusID: status, MoverID: atual.ID, DepoisDeID: ref})
		if errV != nil {
			return pgtype.Text{}, fmt.Errorf("vizinhos da tarefa: %w", errV)
		}
		ordem, err = chaveVizinhos(v.Anterior, v.Seguinte, v.Achou)
	case atual.ListaID != lista || atual.StatusID != status:
		ordem, err = noFim(q.UltimaOrdemTarefa(ctx, db.UltimaOrdemTarefaParams{TenantID: tenant, ListaID: lista, StatusID: status}))
	default:
		return pgtype.Text{}, nil
	}
	return pgtype.Text{String: ordem, Valid: err == nil}, err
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

// lugarNovo é o destino já conferido; ordem inválida = não mexe na ordem.
type lugarNovo struct {
	listaID, statusID, espacoID pgtype.UUID
	ordem                       pgtype.Text
}

// gravarLugar grava lista, status e ordem já conferidos, publica os eventos e avisa a tela; o mesmo lugar sem ordem
// nova não faz nada.
func gravarLugar(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, atual db.TravarLugarTarefaRow, n lugarNovo) error {
	if atual.ListaID == n.listaID && atual.StatusID == n.statusID && !n.ordem.Valid {
		return nil
	}
	q := db.New(tx)
	novo, err := q.GravarLugarTarefa(ctx, db.GravarLugarTarefaParams{ListaID: n.listaID, Ordem: n.ordem, UsuarioID: quem.UsuarioID, TenantID: quem.TenantID, ID: atual.ID, StatusID: n.statusID})
	if err != nil {
		return fmt.Errorf("gravar lugar: %w", err)
	}
	if err := publicarLugar(ctx, tx, quem, atual, novo); err != nil {
		return err
	}
	return avisarClickNM(ctx, q, quem.TenantID, n.espacoID, n.listaID)
}

// ConferirDestino lê a lista (privada que a pessoa não vê = 404) e exige que o status valha nela (422).
func ConferirDestino(ctx context.Context, q *db.Queries, quem sessao.Identidade, listaID, statusID pgtype.UUID) (noStatus, error) {
	if !listaID.Valid {
		return noStatus{}, Regra422(tituloStatusNaLista)
	}
	lista, err := CarregarNo(ctx, q, quem, NoLista, listaID)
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
	return noStatus{}, Regra422(tituloStatusNaLista)
}

// publicarLugar publica status_mudou, movida (se trocou de lista) e concluida (se entrou no fechado), na transação.
func publicarLugar(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, atual db.TravarLugarTarefaRow, novo db.GravarLugarTarefaRow) error {
	instante, fonte := time.Now().UTC().Format(time.RFC3339Nano), FonteDe(ctx, quem)
	id := novo.ID.String()
	evs := []eventos.Evento{}
	if atual.StatusID != novo.StatusID {
		d := DadosDoFato(novo.ID, fonte, "grupo", novo.Grupo).ComID("listaId", novo.ListaID).
			ComID("deStatusId", atual.StatusID).ComID("paraStatusId", novo.StatusID)
		evs = append(evs, eventos.Evento{Nome: EventoStatusMudou, Chave: id + "|status|" + instante, Dados: d})
	}
	if atual.ListaID != novo.ListaID {
		d := DadosDoFato(novo.ID, fonte).ComID("deListaId", atual.ListaID).ComID("paraListaId", novo.ListaID)
		evs = append(evs, eventos.Evento{Nome: EventoMovida, Chave: id + "|lista|" + instante, Dados: d})
	}
	if novo.Status == "concluida" && atual.Status != "concluida" {
		d := DadosDoFato(novo.ID, fonte).ComID("concluidaPorId", quem.UsuarioID)
		evs = append(evs, eventos.Evento{Nome: EventoConcluida, Chave: id + "|" + instante, Dados: d})
	}
	for _, e := range evs {
		if err := eventos.Publicar(ctx, tx, quem.TenantID, e); err != nil {
			return fmt.Errorf("publicar %s: %w", e.Nome, err)
		}
	}
	return nil
}
