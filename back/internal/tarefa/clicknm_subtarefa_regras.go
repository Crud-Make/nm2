package tarefa

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// maxNiveis é o fundo da árvore de subtarefas (spec 055, item 11): a tarefa de cima é o nível 1.
const maxNiveis = 7

const (
	tituloNiveis = "Subtarefa acima de 7 níveis"
	tituloCiclo  = "A tarefa não pode ser subtarefa de si mesma nem de uma subtarefa dela"
	tituloLista  = "Lista não encontrada"
	tituloPai    = "Tarefa de cima não encontrada"
)

// primeiroNaoIniciado é o primeiro status em vigor do grupo não iniciado da lista; sem lista ou sem o grupo volta
// inválido, sem erro.
func primeiroNaoIniciado(ctx context.Context, q *db.Queries, tenant, lista pgtype.UUID) (pgtype.UUID, error) {
	if !lista.Valid {
		return pgtype.UUID{}, nil
	}
	id, err := q.PrimeiroStatusDoGrupo(ctx, db.PrimeiroStatusDoGrupoParams{TenantID: tenant, ListaID: lista, Grupo: "nao_iniciado"})
	if semLinha(err) {
		return pgtype.UUID{}, nil
	}
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("primeiro status não iniciado: %w", err)
	}
	return id, nil
}

// conferirPai aceita o pai visível se a subárvore de id (nenhuma, na criação) couber em 7 níveis e não fechar ciclo.
func conferirPai(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, pai, id pgtype.UUID) (db.AcessoDaTarefaRow, error) {
	q := db.New(tx)
	a, err := tarefaVisivel(ctx, tx, quem, pai)
	if errors.Is(err, ErrNaoEncontrada) {
		return a, regra422(tituloPai)
	}
	if err != nil {
		return a, err
	}
	abaixo := int32(0)
	if id.Valid {
		ciclo, err := q.EhDescendente(ctx, db.EhDescendenteParams{TenantID: quem.TenantID, TarefaID: pai, AncestralID: id})
		if err != nil {
			return a, fmt.Errorf("conferir ciclo: %w", err)
		}
		if ciclo {
			return a, regra422(tituloCiclo)
		}
		if abaixo, err = q.NiveisAbaixo(ctx, db.NiveisAbaixoParams{TenantID: quem.TenantID, ID: id}); err != nil {
			return a, fmt.Errorf("níveis abaixo: %w", err)
		}
	}
	nivel, err := q.ProfundidadeTarefa(ctx, db.ProfundidadeTarefaParams{TenantID: quem.TenantID, ID: pai})
	if err != nil {
		return a, fmt.Errorf("profundidade: %w", err)
	}
	if nivel+1+abaixo > maxNiveis {
		return a, regra422(tituloNiveis)
	}
	return a, nil
}

// Lugar é onde a tarefa nova nasce: lista, status e a ordem no fim do status.
type Lugar struct {
	ListaID, StatusID, EspacoID pgtype.UUID
	Ordem                       pgtype.Text
}

// lugarDaNova decide o lugar: a subtarefa vai para a lista da pai, no primeiro não iniciado; a com lista confere o
// status dado (422) ou usa o primeiro não iniciado; sem nenhum dos dois, a Entrada (entrarNaEntrada) decide depois.
func lugarDaNova(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, pai, lista, status pgtype.UUID) (Lugar, error) {
	q := db.New(tx)
	var l Lugar
	switch {
	case pai.Valid:
		a, err := conferirPai(ctx, tx, quem, pai, pgtype.UUID{})
		if err != nil {
			return l, err
		}
		l.ListaID, l.EspacoID, status = a.ListaID, a.EspacoID, pgtype.UUID{}
	case lista.Valid:
		n, err := carregarNo(ctx, q, quem, noLista, lista)
		if errors.Is(err, ErrNoNaoEncontrado) {
			return l, regra422(tituloLista)
		}
		if err != nil {
			return l, err
		}
		l.ListaID, l.EspacoID = lista, n.espacoID
	default:
		return l, nil
	}
	var err error
	if l.StatusID, err = statusDaNova(ctx, q, quem, l.ListaID, status); err != nil || !l.StatusID.Valid {
		return l, err
	}
	ordem, err := noFim(q.UltimaOrdemTarefa(ctx, db.UltimaOrdemTarefaParams{TenantID: quem.TenantID, ListaID: l.ListaID, StatusID: l.StatusID}))
	l.Ordem = pgtype.Text{String: ordem, Valid: err == nil}
	return l, err
}

// statusDaNova confere o status dado contra a lista (422) ou devolve o primeiro não iniciado.
func statusDaNova(ctx context.Context, q *db.Queries, quem sessao.Identidade, lista, status pgtype.UUID) (pgtype.UUID, error) {
	if !lista.Valid {
		return pgtype.UUID{}, nil
	}
	if !status.Valid {
		return primeiroNaoIniciado(ctx, q, quem.TenantID, lista)
	}
	if _, err := conferirDestino(ctx, q, quem, lista, status); err != nil {
		return pgtype.UUID{}, err
	}
	return status, nil
}
