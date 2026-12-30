package tarefa

import (
	"context"
	"slices"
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

// contarPagina conta as tarefas e o que vem com elas; da apagada no NM e da presa em outro espaço, que a gravação não vai levar
// para o novo, não vem comentário nem anexo.
func (e *execucao) contarPagina(ctx context.Context, onde lugarClickUp, ts []clickup.Tarefa) ([]conflitoLido, error) {
	noNM, err := e.doMapa(ctx, db.New(e.banco), tipoMapaTarefa, idsExternos(ts))
	if err != nil {
		return nil, err
	}
	mudancas, err := e.conferirConflitos(ctx, ts)
	if err != nil {
		return nil, err
	}
	ficam := slices.DeleteFunc(idsExternos(ts), func(id string) bool { return len(mudancas[id].ClickUp) > 0 && !mudancas[id].conflito() })
	presas, err := tarefasPresas(ctx, e, db.New(e.banco), ficam)
	if err != nil {
		return nil, err
	}
	var conflitos []conflitoLido
	for _, t := range ts {
		m := mudancas[t.ID]
		_, ja := noNM[t.ID]
		if e.contarTarefa(t, ja, m); m.conflito() {
			conflitos = append(conflitos, conflitoLido{t, append(m.NM, m.ClickUp...)})
		}
		if contemTexto(m.NM, apagadaNoNM) || slices.Contains(presas, t.ID) {
			continue
		}
		if err := e.contarComentarios(ctx, t); err != nil {
			return nil, err
		}
		if err := e.contarAnexos(ctx, onde, t); err != nil {
			return nil, err
		}
	}
	return conflitos, nil
}

// contarTarefa separa a nova da que já está no NM; a mudada nos dois lados é conflito e conta como pendente.
func (e *execucao) contarTarefa(t clickup.Tarefa, jaNoNM bool, m mudancaDosLados) {
	it := e.previa.item(tipoDaTarefa(t))
	switch {
	case !jaNoNM:
		it.Novos++
	case m.conflito():
		it.Pendentes++
	case len(m.ClickUp) > 0:
		it.AAtualizar++
	default:
		it.SemMudanca++
	}
}

// contarComentarios conta os comentários e as respostas; as respostas só são lidas quando o comentário já está no NM, para
// saber quais são novas.
func (e *execucao) contarComentarios(ctx context.Context, t clickup.Tarefa) error {
	cs, err := e.lerComentarios(ctx, t)
	if err != nil {
		return err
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
		rs, err := e.lerRespostas(ctx, t, c.ID)
		if err != nil {
			return err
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
	t, err := e.comAnexos(ctx, t)
	if err != nil {
		return err
	}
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
