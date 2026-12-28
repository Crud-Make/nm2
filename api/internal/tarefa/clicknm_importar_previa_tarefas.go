package tarefa

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// conflitoLido é a tarefa mudada nos dois lados e os campos do NM e do ClickUp que divergem.
type conflitoLido struct {
	tarefa clickup.Tarefa
	campos []string
}

func tipoDaTarefa(t clickup.Tarefa) string {
	if t.Pai != "" {
		return tipoSubtarefa
	}
	return tipoMapaTarefa
}

// previaDaPagina conta uma página da lista com o filtro que a gravação vai usar: a lista que ainda não está no NM ela lê
// inteira.
func (e *execucao) previaDaPagina(ctx context.Context, onde lugarClickUp) error {
	desde := e.mudadasDesde(onde.Lista)
	if onde.Nova {
		desde = time.Time{}
	}
	proximo, ultima := cursorImportacao{Fase: fasePrevia, Pagina: e.cursor.Pagina + 1}, true
	livre, err := e.listaLivre(ctx, onde)
	if err != nil {
		return err
	}
	var ts []clickup.Tarefa
	if livre {
		if ts, ultima, err = e.lerPagina(ctx, onde, e.cursor.Pagina, desde); err != nil {
			return err
		}
	}
	conflitos, err := e.contarPagina(ctx, onde, ts)
	if err != nil {
		return err
	}
	if ultima {
		proximo.Pagina = 0
		e.previa.ProximaVez++
		e.contagem(tipoMapaLista).Feitos++
	}
	e.somarTotal(tipoMapaTarefa, len(ts))
	e.contagem(tipoMapaTarefa).Feitos += len(ts)
	return e.gravar(ctx, proximo, func(tx pgx.Tx) error {
		for _, c := range conflitos {
			if err := e.registrarConflito(ctx, tx, c.tarefa, c.campos); err != nil {
				return err
			}
		}
		return nil
	})
}

// contarPagina conta as tarefas e o que vem com elas.
func (e *execucao) contarPagina(ctx context.Context, onde lugarClickUp, ts []clickup.Tarefa) ([]conflitoLido, error) {
	for _, t := range ts {
		if err := e.contarComentarios(ctx, t); err != nil {
			return nil, err
		}
		if err := e.contarAnexos(ctx, onde, t); err != nil {
			return nil, err
		}
	}
	return e.contarTarefas(ctx, ts)
}

// contarTarefas separa as novas das que já estão no NM; a mudada nos dois lados é conflito e conta como pendente.
func (e *execucao) contarTarefas(ctx context.Context, ts []clickup.Tarefa) ([]conflitoLido, error) {
	ids := make([]string, 0, len(ts))
	for _, t := range ts {
		ids = append(ids, t.ID)
	}
	q := db.New(e.banco)
	noNM, err := e.doMapa(ctx, q, tipoMapaTarefa, ids)
	if err != nil {
		return nil, err
	}
	var antigas []clickup.Tarefa
	for _, t := range ts {
		if _, ja := noNM[t.ID]; ja {
			antigas = append(antigas, t)
			continue
		}
		e.previa.item(tipoDaTarefa(t)).Novos++
	}
	if len(antigas) == 0 {
		return nil, nil
	}
	mudancas, err := e.mudancasDasTarefas(ctx, q, antigas)
	if err != nil {
		return nil, fmt.Errorf("comparar tarefas: %w", err)
	}
	var conflitos []conflitoLido
	for _, t := range antigas {
		m, it := mudancas[t.ID], e.previa.item(tipoDaTarefa(t))
		switch {
		case len(m.ClickUp) > 0 && len(m.NM) > 0:
			it.Pendentes++
			conflitos = append(conflitos, conflitoLido{t, unirTexto(m.ClickUp, m.NM)})
		case len(m.ClickUp) > 0:
			it.AAtualizar++
		default:
			it.SemMudanca++
		}
	}
	return conflitos, nil
}

// contarComentarios conta os comentários e as respostas; as respostas só são lidas quando o comentário já está no NM, para
// saber quais são novas.
func (e *execucao) contarComentarios(ctx context.Context, t clickup.Tarefa) error {
	cs, err := e.cliente.Comentarios(ctx, t.ID)
	if err != nil {
		return fmt.Errorf("comentários da tarefa: %w", err)
	}
	noNM, err := e.comentariosNoNM(ctx, cs)
	if err != nil {
		return err
	}
	it := e.previa.item(tipoPreviaComentario)
	for _, c := range cs {
		if _, ja := noNM[c.ID]; !ja {
			it.Novos += 1 + max(int(c.Respostas), 0)
			continue
		}
		it.SemMudanca++
		if c.Respostas <= 0 {
			continue
		}
		rs, err := e.cliente.Respostas(ctx, c.ID)
		if err != nil {
			return fmt.Errorf("respostas do comentário: %w", err)
		}
		velhas, err := e.comentariosNoNM(ctx, rs)
		if err != nil {
			return err
		}
		it.SemMudanca += len(velhas)
		it.Novos += len(rs) - len(velhas)
	}
	return nil
}

func (e *execucao) comentariosNoNM(ctx context.Context, cs []clickup.Comentario) (map[string]pgtype.UUID, error) {
	ids := make([]string, 0, len(cs))
	for _, c := range cs {
		ids = append(ids, c.ID)
	}
	return e.doMapa(ctx, db.New(e.banco), tipoPreviaComentario, ids)
}

// contarAnexos conta os anexos; o acima do limite fica bloqueado.
func (e *execucao) contarAnexos(ctx context.Context, onde lugarClickUp, t clickup.Tarefa) error {
	ids := make([]string, 0, len(t.Anexos))
	for _, a := range t.Anexos {
		ids = append(ids, a.ID)
	}
	noNM, err := e.doMapa(ctx, db.New(e.banco), tipoPreviaAnexo, ids)
	if err != nil {
		return err
	}
	it := e.previa.item(tipoPreviaAnexo)
	for _, a := range t.Anexos {
		_, ja := noNM[a.ID]
		switch {
		case ja:
			it.SemMudanca++
		case a.Tamanho > clickup.MaxAnexo:
			it.Bloqueados++
			e.bloquear(tipoPreviaAnexo, a.ID, motivoAnexoGrande, onde, 0)
		default:
			it.Novos++
		}
	}
	return nil
}

// unirTexto junta as duas listas sem repetir.
func unirTexto(a, b []string) []string {
	var us []string
	for _, s := range append(append([]string{}, a...), b...) {
		if !contemTexto(us, s) {
			us = append(us, s)
		}
	}
	return us
}
