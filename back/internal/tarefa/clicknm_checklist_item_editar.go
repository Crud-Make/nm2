package tarefa

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// EdicaoItem é o PATCH do item: texto, responsável (MudarResponsavel com inválido = tira), feito, pai e posição.
type EdicaoItem struct {
	Texto                      *string
	MudarResponsavel, MudarPai bool
	ResponsavelID, PaiID       pgtype.UUID
	Feito                      *bool
	Posicao                    *Posicao
}

// EditarItem muda o item; marcar feito grava quem e quando, desmarcar limpa; o pai segue a regra de um nível (422).
func EditarItem(ctx context.Context, b Transacional, quem sessao.Identidade, id pgtype.UUID, e EdicaoItem) (ItemChecklist, error) {
	p := db.EditarItemChecklistParams{TenantID: quem.TenantID, ID: id, MudarResponsavel: e.MudarResponsavel,
		ResponsavelID: e.ResponsavelID, MudarPai: e.MudarPai, PaiID: e.PaiID, UsuarioID: quem.UsuarioID}
	if e.Texto != nil {
		t := strings.TrimSpace(*e.Texto)
		if textoInvalido(t, 500) {
			return ItemChecklist{}, regra422(tituloTextoItem)
		}
		p.Texto = pgtype.Text{String: t, Valid: true}
	}
	if e.Feito != nil {
		p.Feito = pgtype.Bool{Bool: *e.Feito, Valid: true}
	}
	var tarefa pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		i, err := itemVisivel(ctx, tx, quem, id)
		if err != nil {
			return err
		}
		tarefa = i.TarefaID
		return editarItemNaTransacao(ctx, tx, quem.TenantID, i, e, p)
	})
	if err != nil {
		return ItemChecklist{}, err
	}
	return umItem(ctx, b, quem.TenantID, tarefa, id)
}

func editarItemNaTransacao(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, i db.BuscarItemChecklistRow, e EdicaoItem, p db.EditarItemChecklistParams) error {
	if _, err := travarLinha(ctx, tx, tenant, i.TarefaID); err != nil {
		return err
	}
	q := db.New(tx)
	if e.Posicao != nil || e.MudarPai {
		pai := i.PaiID
		if e.MudarPai {
			pai = e.PaiID
		}
		ordem, err := ordemDoItem(ctx, q, tenant, i.ChecklistID, pai, i.ID, e.Posicao)
		if err != nil {
			return err
		}
		p.Ordem = pgtype.Text{String: ordem, Valid: true}
	}
	n, err := q.EditarItemChecklist(ctx, p)
	if err != nil {
		return itemDaFK("editar item", err)
	}
	if n == 0 {
		return regra422(tituloNivelItem)
	}
	return nil
}

// ApagarItem apaga o item e os de baixo (cascade).
func ApagarItem(ctx context.Context, b Transacional, quem sessao.Identidade, id pgtype.UUID) error {
	return eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		i, err := itemVisivel(ctx, tx, quem, id)
		if err != nil {
			return err
		}
		if _, err := travarLinha(ctx, tx, quem.TenantID, i.TarefaID); err != nil {
			return err
		}
		if _, err := db.New(tx).ApagarItemChecklist(ctx, db.ApagarItemChecklistParams{TenantID: quem.TenantID, ID: id}); err != nil {
			return fmt.Errorf("apagar item: %w", err)
		}
		return nil
	})
}
