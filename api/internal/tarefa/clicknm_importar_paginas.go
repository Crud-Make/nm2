package tarefa

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// As fases de tarefas, ligações e comentários percorrem as listas importadas, página por página (100 tarefas). Cursor:
// Lista = a lista do ClickUp atual, Pagina = a próxima página; Pagina -1 = a lista acabou.

const listaAcabou = -1

// paginaImportacao é a unidade dessas fases: uma página de uma lista do ClickUp, já lida, e o cursor seguinte.
type paginaImportacao struct {
	lista   string
	listaNM pgtype.UUID
	tarefas []clickup.Tarefa
	proximo cursorImportacao
}

// proximaPagina lê a próxima página da fase fora de transação; fim = não há mais listas.
func (e *execucao) proximaPagina(ctx context.Context) (paginaImportacao, bool, error) {
	lista, pagina := e.cursor.Lista, e.cursor.Pagina
	listaNM, achou, err := e.listaDoCursor(ctx, lista, pagina)
	if err != nil || !achou {
		return paginaImportacao{}, !achou, err
	}
	if lista != listaNM.externo {
		lista, pagina = listaNM.externo, 0
	}
	p := paginaImportacao{lista: lista, listaNM: listaNM.interno,
		proximo: cursorImportacao{Fase: e.cursor.Fase, Lista: lista, Pagina: pagina + 1, Desde: e.cursor.Desde}}
	ts, ultima, err := e.cliente.Tarefas(ctx, lista, pagina, e.mudadasDesde(lista))
	if r, ok := errors.AsType[*clickup.ErrResposta](err); ok {
		// a lista sumiu ou ficou sem acesso no ClickUp: segue para a próxima e avisa uma vez, na fase de tarefas
		if e.cursor.Fase == faseTarefas {
			e.relatorio.falhou(falhaImportacao{Tipo: "lista", IDExterno: lista, Motivo: fmt.Sprintf("o ClickUp recusou a lista (%d)", r.Status),
				semPerda: r.Status == http.StatusNotFound})
		}
		ts, ultima, err = nil, true, nil
	}
	if err != nil {
		return p, false, fmt.Errorf("tarefas da lista: %w", err)
	}
	p.tarefas = ts
	if ultima {
		p.proximo.Pagina = listaAcabou
	}
	return p, false, nil
}

type parMapa struct {
	externo string
	interno pgtype.UUID
}

// listaDoCursor é a lista em andamento, ou a seguinte no mapa quando a do cursor acabou (ou é o começo).
func (e *execucao) listaDoCursor(ctx context.Context, lista string, pagina int) (parMapa, bool, error) {
	q := db.New(e.banco)
	if lista != "" && pagina != listaAcabou {
		m, err := e.doMapa(ctx, q, "lista", []string{lista})
		if err != nil {
			return parMapa{}, false, err
		}
		if id, ok := m[lista]; ok {
			return parMapa{lista, id}, true, nil
		}
	}
	r, err := q.ProximoDoMapa(ctx, db.ProximoDoMapaParams{TenantID: e.tenant, Fonte: FonteClickUp, Tipo: "lista", ImportacaoID: e.id, Depois: lista})
	if errors.Is(err, pgx.ErrNoRows) {
		return parMapa{}, false, nil
	}
	if err != nil {
		return parMapa{}, false, fmt.Errorf("próxima lista: %w", err)
	}
	return parMapa{r.IDExterno, r.IDInterno}, true, nil
}

// porItem roda cada item num savepoint: a falha do item vai para o relatório e a página segue.
func (e *execucao) porItem(ctx context.Context, tx pgx.Tx, f falhaImportacao, gravar func(tx pgx.Tx) error) error {
	err := pgx.BeginFunc(ctx, tx, gravar)
	if err == nil {
		return nil
	}
	if ctx.Err() != nil {
		return fmt.Errorf("importar %s: %w", f.Tipo, err)
	}
	f.Motivo = motivoDaFalha(err, f.Motivo)
	e.relatorio.falhou(f)
	return nil
}

// motivoDaFalha é o texto curto para a pessoa: a regra de negócio diz o título; o resto, o padrão de quem chama.
func motivoDaFalha(err error, padrao string) string {
	if r, ok := errors.AsType[*ErrRegraClickNM](err); ok {
		return r.Titulo
	}
	if v, ok := errors.AsType[*ErrVinculo](err); ok {
		return v.Titulo
	}
	return padrao
}
