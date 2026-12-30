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
	c := e.cursor
	listaNM, achou, err := e.listaDoCursor(ctx, c.Lista, c.Pagina)
	if err != nil || !achou {
		return paginaImportacao{}, !achou, err
	}
	if c.Lista != listaNM.externo {
		c = cursorImportacao{Fase: c.Fase, Lista: listaNM.externo, Desde: c.Desde}
	}
	p := paginaImportacao{lista: c.Lista, listaNM: listaNM.interno, proximo: fimDaLista(c)}
	onde := e.lugarDaLista(c.Lista)
	livre, err := e.listaLivre(ctx, onde)
	if err != nil || !livre {
		return p, false, err
	}
	if p.tarefas, p.proximo, err = e.lerPagina(ctx, onde, c, e.mudadasDesde(c.Lista)); err != nil {
		return p, false, err
	}
	if c.Fase != faseTarefas { // é ela que leva a tarefa para o lugar novo
		presas, err := tarefasPresas(ctx, e, db.New(e.banco), idsExternos(p.tarefas))
		if err != nil {
			return p, false, err
		}
		p.tarefas = slices.DeleteFunc(p.tarefas, func(t clickup.Tarefa) bool { return slices.Contains(presas, t.ID) })
	}
	return p, false, nil
}

// fimDaLista é o cursor depois da última página da lista.
func fimDaLista(c cursorImportacao) cursorImportacao {
	c.Pagina, c.Arquivados, c.Ativas = listaAcabou, false, false
	return c
}

// passada trata a página que veio da lista: a de lugar arquivado fica arquivada (spec 102, cenário 27) e, acabadas as
// ativas, seguem as arquivadas. A documentação do ClickUp não diz se archived=true repete as ativas, nem com qual dos dois
// vêm as de lugar arquivado: a ativa que já veio é tirada.
func passada(onde lugarClickUp, c cursorImportacao, ts []clickup.Tarefa, ultima bool) ([]clickup.Tarefa, cursorImportacao) {
	if c.Arquivados {
		ts = slices.DeleteFunc(ts, func(t clickup.Tarefa) bool { return !t.Arquivada && (c.Ativas || !onde.Arquivado) })
	} else {
		c.Ativas = c.Ativas || len(ts) > 0
	}
	for i := range ts {
		ts[i].Arquivada = ts[i].Arquivada || onde.Arquivado
	}
	switch {
	case !ultima:
		c.Pagina++
	case !c.Arquivados:
		c.Pagina, c.Arquivados = 0, true
	default:
		c = fimDaLista(c)
	}
	return ts, c
}

// lerPagina lê a página da lista em que c está, sem as tarefas que não podem entrar (spec 102, cenário 9), e devolve o
// cursor da seguinte.
func (e *execucao) lerPagina(ctx context.Context, onde lugarClickUp, c cursorImportacao, desde time.Time) ([]clickup.Tarefa, cursorImportacao, error) {
	ts, ultima, err := e.cliente.Tarefas(ctx, onde.Lista, c.Pagina, desde, c.Arquivados)
	avisa := e.cursor.Fase == faseTarefas || e.cursor.Fase == fasePrevia // as outras fases releem as mesmas páginas
	if r, ok := errors.AsType[*clickup.ErrResposta](err); ok {
		// a lista sumiu ou ficou sem acesso no ClickUp: segue para a próxima
		if avisa {
			e.relatorio.falhou(falhaImportacao{Tipo: "lista", IDExterno: onde.Lista, Motivo: fmt.Sprintf("o ClickUp recusou a lista (%d)", r.Status),
				semPerda: r.Status == http.StatusNotFound})
		}
		return nil, fimDaLista(c), nil
	}
	if err != nil {
		return nil, c, fmt.Errorf("tarefas da lista: %w", err)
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
	ts, c = passada(onde, c, ts, ultima)
	livres, err := e.tarefasLivres(ctx, onde, ts)
	if err == nil {
		err = juntarEquipes(ctx, e, livres)
	}
	return e.relatorio.anotarTarefas(livres...), c, err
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
