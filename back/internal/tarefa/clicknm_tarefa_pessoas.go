package tarefa

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

const tituloTags = "Tag que não é do espaço da tarefa"

// Listas são os responsáveis, observadores e tags da tarefa; nil = não muda (no PATCH), vazio = tira todos.
type Listas struct {
	ResponsavelIDs, ObservadorIDs, TagIDs []pgtype.UUID
}

func (l Listas) vazia() bool {
	return l.ResponsavelIDs == nil && l.ObservadorIDs == nil && l.TagIDs == nil
}

// conferirPessoas confere de uma vez que os usuários são do tenant (404 do responsável, como na 045); id inválido
// (sem responsável) passa.
func (d Donos) conferirPessoas(ctx context.Context, tenant pgtype.UUID, ids ...[]pgtype.UUID) error {
	var todos []pgtype.UUID
	for _, l := range ids {
		for _, id := range l {
			if id.Valid {
				todos = append(todos, id)
			}
		}
	}
	if len(todos) == 0 {
		return nil
	}
	nomes, err := d.Nomes(ctx, tenant, todos)
	if err != nil {
		return fmt.Errorf("conferir pessoas: %w", err)
	}
	for _, id := range todos {
		if _, ok := nomes[id]; !ok {
			return &ErrVinculo{tituloResponsavel}
		}
	}
	return nil
}

// aplicarListas troca as listas presentes; a tag tem que ser do espaço da lista da tarefa (422). O responsavel_id
// (o primeiro) já foi gravado por quem chama, na mesma transação.
func aplicarListas(ctx context.Context, tx pgx.Tx, tenant, id pgtype.UUID, l Listas) error {
	q := db.New(tx)
	if l.ResponsavelIDs != nil {
		if err := q.TrocarResponsaveis(ctx, db.TrocarResponsaveisParams{TenantID: tenant, TarefaID: id, UsuarioIds: l.ResponsavelIDs}); err != nil {
			return pessoaDaFK("trocar responsáveis", err)
		}
	}
	if l.ObservadorIDs != nil {
		if err := q.TrocarObservadores(ctx, db.TrocarObservadoresParams{TenantID: tenant, TarefaID: id, UsuarioIds: l.ObservadorIDs}); err != nil {
			return pessoaDaFK("trocar observadores", err)
		}
	}
	if l.TagIDs == nil {
		return nil
	}
	fora, err := q.TagsForaDoEspacoDaTarefa(ctx, db.TagsForaDoEspacoDaTarefaParams{TenantID: tenant, TagIds: l.TagIDs, TarefaID: id})
	if err != nil {
		return fmt.Errorf("conferir tags: %w", err)
	}
	if len(fora) > 0 {
		return regra422(tituloTags)
	}
	if err := q.TrocarTagsTarefa(ctx, db.TrocarTagsTarefaParams{TenantID: tenant, TarefaID: id, TagIds: l.TagIDs}); err != nil {
		return fmt.Errorf("trocar tags: %w", err)
	}
	return nil
}

// pessoaDaFK: o usuário conferido que sumiu (ou é de outro tenant) antes da gravação vira o 404 do responsável.
func pessoaDaFK(onde string, err error) error {
	if pe, ok := errors.AsType[*pgconn.PgError](err); ok && pe.Code == "23503" {
		return &ErrVinculo{tituloResponsavel}
	}
	return fmt.Errorf("%s: %w", onde, err)
}

// idsDoCorpo lê a lista de uuid do corpo (até maximo, sem repetir); ausente fica nil, presente vazia fica vazia.
func idsDoCorpo(ss *[]string, maximo int) ([]pgtype.UUID, bool) {
	if ss == nil {
		return nil, true
	}
	if len(*ss) > maximo {
		return nil, false
	}
	ids := make([]pgtype.UUID, len(*ss))
	visto := map[pgtype.UUID]bool{}
	for i, s := range *ss {
		if ids[i].Scan(s) != nil || visto[ids[i]] {
			return nil, false
		}
		visto[ids[i]] = true
	}
	return ids, true
}

// primeiroDe é o responsavel_id da lista: o primeiro, ou nenhum.
func primeiroDe(ids []pgtype.UUID) pgtype.UUID {
	if len(ids) == 0 {
		return pgtype.UUID{}
	}
	return ids[0]
}
