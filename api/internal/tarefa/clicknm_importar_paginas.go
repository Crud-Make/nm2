package tarefa

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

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

// proximaPagina lê a próxima página da fase fora de transação, só com as tarefas que podem entrar; fim = não há mais
// listas.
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
	onde := e.lugarDaLista(lista)
	livre, err := e.listaLivre(ctx, onde)
	if err != nil {
		return p, false, err
	}
	ultima := true
	if livre {
		if p.tarefas, ultima, err = e.lerPagina(ctx, onde, pagina, e.mudadasDesde(lista)); err != nil {
			return p, false, err
		}
		if e.cursor.Fase != faseTarefas { // é ela que leva a tarefa para o lugar novo
			presas, err := tarefasPresas(ctx, e, db.New(e.banco), idsExternos(p.tarefas))
			if err != nil {
				return p, false, err
			}
			p.tarefas = slices.DeleteFunc(p.tarefas, func(t clickup.Tarefa) bool { return slices.Contains(presas, t.ID) })
		}
	}
	if ultima {
		p.proximo.Pagina = listaAcabou
	}
	return p, false, nil
}

// lerPagina lê uma página da lista e tira as tarefas que não podem entrar (spec 102, cenário 9).
func (e *execucao) lerPagina(ctx context.Context, onde lugarClickUp, pagina int, desde time.Time) ([]clickup.Tarefa, bool, error) {
	ts, ultima, err := e.cliente.Tarefas(ctx, onde.Lista, pagina, desde)
	avisa := e.cursor.Fase == faseTarefas || e.cursor.Fase == fasePrevia // as outras fases releem as mesmas páginas
	if r, ok := errors.AsType[*clickup.ErrResposta](err); ok {
		// a lista sumiu ou ficou sem acesso no ClickUp: segue para a próxima
		if avisa {
			e.relatorio.falhou(falhaImportacao{Tipo: "lista", IDExterno: onde.Lista, Motivo: fmt.Sprintf("o ClickUp recusou a lista (%d)", r.Status),
				semPerda: r.Status == http.StatusNotFound})
		}
		return nil, true, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("tarefas da lista: %w", err)
	}
	// a que está em várias listas só entra pela de origem, que pode ser privada: vai para o relatório sem o nome (cenário 15)
	ts = slices.DeleteFunc(ts, func(t clickup.Tarefa) bool {
		if t.Lista.ID == "" || string(t.Lista.ID) == onde.Lista {
			return false
		}
		f := falhaImportacao{Tipo: "outra_lista", IDExterno: t.ID, TarefaIDExterno: t.ID,
			Motivo: "está em mais de uma lista no ClickUp e só entra pela de origem"}
		if avisa && t.Pai == "" && !slices.Contains(e.relatorio.Falhas, f) {
			e.relatorio.falhou(f)
		}
		return true
	})
	livres, err := e.tarefasLivres(ctx, onde, ts)
	if err == nil {
		err = juntarEquipes(ctx, e, livres)
	}
	return e.relatorio.anotarTarefas(livres...), ultima, err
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
	return e.proximaLista(ctx, lista)
}

// proximaLista é a lista seguinte do mapa que foi liberada nesta rodada.
func (e *execucao) proximaLista(ctx context.Context, depois string) (parMapa, bool, error) {
	q := db.New(e.banco)
	for {
		r, err := q.ProximoDoMapa(ctx, db.ProximoDoMapaParams{TenantID: e.tenant, Fonte: FonteClickUp, Tipo: tipoMapaLista,
			ImportacaoID: e.id, Depois: depois})
		if errors.Is(err, pgx.ErrNoRows) {
			return parMapa{}, false, nil
		}
		if err != nil {
			return parMapa{}, false, fmt.Errorf("próxima lista: %w", err)
		}
		if e.daRodada(r.IDExterno) {
			return parMapa{r.IDExterno, r.IDInterno}, true, nil
		}
		depois = r.IDExterno
	}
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
