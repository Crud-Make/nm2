package tarefa

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Limites do checklist (contrato Checklist e TarefaCompleta).
const (
	maxChecklists    = 50
	maxItensPorLista = 500
)

const (
	tituloNomeChecklist = "Nome do checklist deve ter de 1 a 200 caracteres"
	tituloTextoItem     = "Texto do item deve ter de 1 a 500 caracteres"
	tituloMuitos        = "Limite de checklists ou de itens atingido"
	tituloNivelItem     = "Item só tem um nível: o de cima não pode ter pai, e o que tem filhos não desce"
)

func textoInvalido(s string, maximo int) bool {
	n := utf8.RuneCountInString(s)
	return n < 1 || n > maximo || temNUL(s)
}

// CriarChecklist cria o checklist no fim da tarefa, com os itens dados na ordem (spec 055, item 12).
func CriarChecklist(ctx context.Context, b Transacional, quem sessao.Identidade, tarefa pgtype.UUID, nome string, itens []string) (Checklist, error) {
	nome = strings.TrimSpace(nome)
	if textoInvalido(nome, 200) {
		return Checklist{}, regra422(tituloNomeChecklist)
	}
	for _, t := range itens {
		if textoInvalido(strings.TrimSpace(t), 500) {
			return Checklist{}, regra422(tituloTextoItem)
		}
	}
	var id pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		id, err = criarChecklistNaTransacao(ctx, tx, quem, tarefa, nome, itens)
		return err
	})
	if err != nil {
		return Checklist{}, err
	}
	return umChecklist(ctx, b, quem.TenantID, tarefa, id)
}

func criarChecklistNaTransacao(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, tarefa pgtype.UUID, nome string, itens []string) (pgtype.UUID, error) {
	if _, err := tarefaVisivel(ctx, tx, quem, tarefa); err != nil {
		return pgtype.UUID{}, err
	}
	if _, err := travarLinha(ctx, tx, quem.TenantID, tarefa); err != nil {
		return pgtype.UUID{}, err
	}
	q := db.New(tx)
	cks, err := q.ChecklistsDaTarefa(ctx, db.ChecklistsDaTarefaParams{TenantID: quem.TenantID, TarefaID: tarefa})
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("checklists da tarefa: %w", err)
	}
	if len(cks) >= maxChecklists {
		return pgtype.UUID{}, regra422(tituloMuitos)
	}
	ordem, err := noFim(q.UltimaOrdemChecklist(ctx, db.UltimaOrdemChecklistParams{TenantID: quem.TenantID, TarefaID: tarefa}))
	if err != nil {
		return pgtype.UUID{}, err
	}
	id, err := q.CriarChecklist(ctx, db.CriarChecklistParams{TenantID: quem.TenantID, TarefaID: tarefa, Nome: nome, Ordem: ordem})
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("criar checklist: %w", err)
	}
	chave := ""
	for _, t := range itens {
		if chave, err = ChaveEntre(chave, ""); err != nil {
			return pgtype.UUID{}, fmt.Errorf("chave do item: %w", err)
		}
		p := db.CriarItemChecklistParams{TenantID: quem.TenantID, ChecklistID: id, Texto: strings.TrimSpace(t), Ordem: chave}
		if _, err := q.CriarItemChecklist(ctx, p); err != nil {
			return pgtype.UUID{}, fmt.Errorf("criar item: %w", err)
		}
	}
	return id, nil
}

// umChecklist relê o checklist já montado (resposta do POST e do PATCH).
func umChecklist(ctx context.Context, b Banco, tenant, tarefa, id pgtype.UUID) (Checklist, error) {
	cks, err := checklistsDaTarefa(ctx, b, tenant, tarefa)
	if err != nil {
		return Checklist{}, err
	}
	for _, c := range cks {
		if c.ID == id.String() {
			return c, nil
		}
	}
	return Checklist{}, ErrChecklistNaoEncontrado
}

// EditarChecklist renomeia e/ou move o checklist entre os da tarefa.
func EditarChecklist(ctx context.Context, b Transacional, quem sessao.Identidade, id pgtype.UUID, nome *string, pos *Posicao) (Checklist, error) {
	p := db.EditarChecklistParams{TenantID: quem.TenantID, ID: id}
	if nome != nil {
		n := strings.TrimSpace(*nome)
		if textoInvalido(n, 200) {
			return Checklist{}, regra422(tituloNomeChecklist)
		}
		p.Nome = pgtype.Text{String: n, Valid: true}
	}
	var tarefa pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		c, err := checklistVisivel(ctx, tx, quem, id)
		if err != nil {
			return err
		}
		tarefa = c.TarefaID
		if _, err := travarLinha(ctx, tx, quem.TenantID, tarefa); err != nil {
			return err
		}
		if p.Ordem, err = ordemDoChecklist(ctx, db.New(tx), quem.TenantID, c, pos); err != nil {
			return err
		}
		if _, err := db.New(tx).EditarChecklist(ctx, p); err != nil {
			return fmt.Errorf("editar checklist: %w", err)
		}
		return nil
	})
	if err != nil {
		return Checklist{}, err
	}
	return umChecklist(ctx, b, quem.TenantID, tarefa, id)
}

func ordemDoChecklist(ctx context.Context, q *db.Queries, tenant pgtype.UUID, c db.BuscarChecklistRow, pos *Posicao) (pgtype.Text, error) {
	if pos == nil {
		return pgtype.Text{}, nil
	}
	ref, err := pos.referencia()
	if err != nil {
		return pgtype.Text{}, err
	}
	v, err := q.VizinhosChecklist(ctx, db.VizinhosChecklistParams{TenantID: tenant, TarefaID: c.TarefaID, MoverID: c.ID, DepoisDeID: ref})
	if err != nil {
		return pgtype.Text{}, fmt.Errorf("vizinhos do checklist: %w", err)
	}
	ordem, err := chaveVizinhos(v.Anterior, v.Seguinte, v.Achou)
	return pgtype.Text{String: ordem, Valid: err == nil}, err
}

// ApagarChecklist apaga o checklist e os itens (cascade).
func ApagarChecklist(ctx context.Context, b Transacional, quem sessao.Identidade, id pgtype.UUID) error {
	return eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		c, err := checklistVisivel(ctx, tx, quem, id)
		if err != nil {
			return err
		}
		if _, err := travarLinha(ctx, tx, quem.TenantID, c.TarefaID); err != nil {
			return err
		}
		if _, err := db.New(tx).ApagarChecklist(ctx, db.ApagarChecklistParams{TenantID: quem.TenantID, ID: id}); err != nil {
			return fmt.Errorf("apagar checklist: %w", err)
		}
		return nil
	})
}
