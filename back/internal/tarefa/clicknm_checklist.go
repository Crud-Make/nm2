package tarefa

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// ErrChecklistNaoEncontrado vira 404: o checklist ou o item não existe, é de outro tenant ou de tarefa que a pessoa não vê.
var ErrChecklistNaoEncontrado = errors.New("checklist não encontrado")

const tituloChecklistNaoEncontrado = "Checklist não encontrado"

// Checklist é o schema Checklist, com os itens na ordem (primeiro nível e, abaixo de cada um, os filhos).
type Checklist struct {
	ID       string          `json:"id"`
	TarefaID string          `json:"tarefaId"`
	Nome     string          `json:"nome"`
	Ordem    string          `json:"ordem"`
	Itens    []ItemChecklist `json:"itens"`
}

// ItemChecklist é o schema ItemChecklist.
type ItemChecklist struct {
	ID          string       `json:"id"`
	ChecklistID string       `json:"checklistId"`
	PaiID       string       `json:"paiId,omitempty"`
	Texto       string       `json:"texto"`
	Responsavel *Responsavel `json:"responsavel,omitempty"`
	Feito       bool         `json:"feito"`
	FeitoEm     *time.Time   `json:"feitoEm,omitempty"`
	FeitoPor    *Responsavel `json:"feitoPor,omitempty"`
	Ordem       string       `json:"ordem"`
}

// checklistsDaTarefa monta os checklists da tarefa com os itens.
func checklistsDaTarefa(ctx context.Context, b Banco, tenant, tarefa pgtype.UUID) ([]Checklist, error) {
	q := db.New(b)
	cks, err := q.ChecklistsDaTarefa(ctx, db.ChecklistsDaTarefaParams{TenantID: tenant, TarefaID: tarefa})
	if err != nil {
		return nil, fmt.Errorf("checklists da tarefa: %w", err)
	}
	itens, err := q.ItensDaTarefa(ctx, db.ItensDaTarefaParams{TenantID: tenant, TarefaID: tarefa})
	if err != nil {
		return nil, fmt.Errorf("itens da tarefa: %w", err)
	}
	out, pos := make([]Checklist, len(cks)), map[pgtype.UUID]int{}
	for i, c := range cks {
		out[i] = Checklist{ID: c.ID.String(), TarefaID: tarefa.String(), Nome: c.Nome, Ordem: c.Ordem, Itens: []ItemChecklist{}}
		pos[c.ID] = i
	}
	for _, it := range ordenarItens(itens) {
		c := &out[pos[it.ChecklistID]]
		c.Itens = append(c.Itens, itemDe(it))
	}
	return out, nil
}

// ordenarItens põe cada filho logo abaixo do pai (a consulta traz o primeiro nível antes dos filhos).
func ordenarItens(itens []db.ItensDaTarefaRow) []db.ItensDaTarefaRow {
	filhos := map[pgtype.UUID][]db.ItensDaTarefaRow{}
	var topo []db.ItensDaTarefaRow
	for _, i := range itens {
		if i.PaiID.Valid {
			filhos[i.PaiID] = append(filhos[i.PaiID], i)
			continue
		}
		topo = append(topo, i)
	}
	out := make([]db.ItensDaTarefaRow, 0, len(itens))
	for _, t := range topo {
		out = append(append(out, t), filhos[t.ID]...)
	}
	return out
}

func itemDe(i db.ItensDaTarefaRow) ItemChecklist {
	return ItemChecklist{ID: i.ID.String(), ChecklistID: i.ChecklistID.String(), PaiID: idOuVazio(i.PaiID), Texto: i.Texto,
		Responsavel: responsavel(i.ResponsavelID, i.ResponsavelNome), Feito: i.FeitoEm.Valid, FeitoEm: instante(i.FeitoEm),
		FeitoPor: responsavel(i.FeitoPor, i.FeitoPorNome), Ordem: i.Ordem}
}

// checklistVisivel carrega o checklist com a regra da tarefa dona (espaço privado = 404).
func checklistVisivel(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID) (db.BuscarChecklistRow, error) {
	c, err := db.New(b).BuscarChecklist(ctx, db.BuscarChecklistParams{TenantID: quem.TenantID, ID: id})
	if semLinha(err) {
		return c, ErrChecklistNaoEncontrado
	}
	if err != nil {
		return c, fmt.Errorf("buscar checklist: %w", err)
	}
	if _, err := tarefaVisivel(ctx, b, quem, c.TarefaID); errors.Is(err, ErrNaoEncontrada) {
		return c, ErrChecklistNaoEncontrado
	} else if err != nil {
		return c, err
	}
	return c, nil
}

// itemVisivel carrega o item com a mesma regra.
func itemVisivel(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID) (db.BuscarItemChecklistRow, error) {
	i, err := db.New(b).BuscarItemChecklist(ctx, db.BuscarItemChecklistParams{TenantID: quem.TenantID, ID: id})
	if semLinha(err) {
		return i, ErrChecklistNaoEncontrado
	}
	if err != nil {
		return i, fmt.Errorf("buscar item: %w", err)
	}
	if _, err := tarefaVisivel(ctx, b, quem, i.TarefaID); errors.Is(err, ErrNaoEncontrada) {
		return i, ErrChecklistNaoEncontrado
	} else if err != nil {
		return i, err
	}
	return i, nil
}
