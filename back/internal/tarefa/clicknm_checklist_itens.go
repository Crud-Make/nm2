package tarefa

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// NovoItem é o item pedido: pai e responsável opcionais, posição nil = fim.
type NovoItem struct {
	Texto                string
	PaiID, ResponsavelID pgtype.UUID
	Posicao              *Posicao
}

// CriarItem acrescenta o item; pai que já tem pai é 422 (um nível só, spec 055, item 12).
func CriarItem(ctx context.Context, b Transacional, quem sessao.Identidade, checklist pgtype.UUID, n NovoItem) (ItemChecklist, error) {
	n.Texto = strings.TrimSpace(n.Texto)
	if textoInvalido(n.Texto, 500) {
		return ItemChecklist{}, regra422(tituloTextoItem)
	}
	var id, tarefa pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		c, err := checklistVisivel(ctx, tx, quem, checklist)
		if err != nil {
			return err
		}
		tarefa = c.TarefaID
		id, err = criarItemNaTransacao(ctx, tx, quem.TenantID, c, n)
		return err
	})
	if err != nil {
		return ItemChecklist{}, err
	}
	return umItem(ctx, b, quem.TenantID, tarefa, id)
}

func criarItemNaTransacao(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, c db.BuscarChecklistRow, n NovoItem) (pgtype.UUID, error) {
	if _, err := travarLinha(ctx, tx, tenant, c.TarefaID); err != nil {
		return pgtype.UUID{}, err
	}
	q := db.New(tx)
	itens, err := q.ItensDaTarefa(ctx, db.ItensDaTarefaParams{TenantID: tenant, TarefaID: c.TarefaID})
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("itens da tarefa: %w", err)
	}
	if contarDoChecklist(itens, c.ID) >= maxItensPorLista {
		return pgtype.UUID{}, regra422(tituloMuitos)
	}
	ordem, err := ordemDoItem(ctx, q, tenant, c.ID, n.PaiID, pgtype.UUID{}, n.Posicao)
	if err != nil {
		return pgtype.UUID{}, err
	}
	p := db.CriarItemChecklistParams{TenantID: tenant, ChecklistID: c.ID, PaiID: n.PaiID, Texto: n.Texto, ResponsavelID: n.ResponsavelID, Ordem: ordem}
	id, err := q.CriarItemChecklist(ctx, p)
	if semLinha(err) {
		return id, regra422(tituloNivelItem)
	}
	if err != nil {
		return id, itemDaFK("criar item", err)
	}
	return id, nil
}

func contarDoChecklist(itens []db.ItensDaTarefaRow, checklist pgtype.UUID) int {
	n := 0
	for _, i := range itens {
		if i.ChecklistID == checklist {
			n++
		}
	}
	return n
}

// ordemDoItem põe o item entre os irmãos (mesmo pai) ou no fim deles.
func ordemDoItem(ctx context.Context, q *db.Queries, tenant, checklist, pai, mover pgtype.UUID, pos *Posicao) (string, error) {
	if pos == nil {
		return noFim(q.UltimaOrdemItemChecklist(ctx, db.UltimaOrdemItemChecklistParams{TenantID: tenant, ChecklistID: checklist, PaiID: pai}))
	}
	ref, err := pos.referencia()
	if err != nil {
		return "", err
	}
	v, err := q.VizinhosItemChecklist(ctx, db.VizinhosItemChecklistParams{TenantID: tenant, ChecklistID: checklist, PaiID: pai, MoverID: mover, DepoisDeID: ref})
	if err != nil {
		return "", fmt.Errorf("vizinhos do item: %w", err)
	}
	return chaveVizinhos(v.Anterior, v.Seguinte, v.Achou)
}

// itemDaFK: pai de outro checklist é 422; responsável de outro tenant é o 404 do responsável.
func itemDaFK(onde string, err error) error {
	if pe, ok := errors.AsType[*pgconn.PgError](err); ok && pe.Code == "23503" && strings.Contains(pe.ConstraintName, "pai") {
		return regra422(tituloNivelItem)
	}
	return pessoaDaFK(onde, err)
}

// umItem relê o item já montado.
func umItem(ctx context.Context, b Banco, tenant, tarefa, id pgtype.UUID) (ItemChecklist, error) {
	cks, err := checklistsDaTarefa(ctx, b, tenant, tarefa)
	if err != nil {
		return ItemChecklist{}, err
	}
	for _, c := range cks {
		for _, i := range c.Itens {
			if i.ID == id.String() {
				return i, nil
			}
		}
	}
	return ItemChecklist{}, ErrChecklistNaoEncontrado
}
