package tarefa

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Fase "comentarios" (spec 055-K): para cada tarefa importada, os comentários e as respostas (autor pelo e-mail; sem
// par, o texto leva "(do ClickUp: Nome)") e os anexos copiados para midias. Grava uma tarefa por transação, com o
// ClickUp lido antes; a tarefa do meio da página guarda o cursor da página (rodar de novo pula o que já está no mapa).

// conversaClickUp é o que a tarefa traz do ClickUp nesta fase, já lido fora da transação.
type conversaClickUp struct {
	tarefa      clickup.Tarefa
	comentarios []clickup.Comentario
	respostas   map[string][]clickup.Comentario
	anexos      []anexoBaixado
}

// importarComentarios é o rodar da fase de comentários.
func importarComentarios(ctx context.Context, e *execucao) (bool, error) {
	p, fim, err := e.proximaPagina(ctx)
	if err != nil || fim {
		return fim, err
	}
	l, err := e.carregarLote(ctx, e.banco, p)
	if err != nil {
		return false, err
	}
	pagina := e.cursor
	for i, t := range p.tarefas {
		cursor := pagina
		if i == len(p.tarefas)-1 {
			cursor = p.proximo
		}
		if err := e.importarConversa(ctx, l, t, cursor); err != nil {
			return false, err
		}
	}
	if len(p.tarefas) == 0 {
		return false, e.gravar(ctx, p.proximo, nil)
	}
	return false, nil
}

// importarConversa lê a conversa e os anexos da tarefa no ClickUp e grava tudo numa transação.
func (e *execucao) importarConversa(ctx context.Context, l *loteTarefas, t clickup.Tarefa, cursor cursorImportacao) error {
	id, ok := l.tarefas[t.ID]
	if !ok {
		return e.gravar(ctx, cursor, nil)
	}
	t, err := e.comAnexos(ctx, t)
	if err != nil {
		return err
	}
	c, err := e.lerConversa(ctx, t)
	if err != nil {
		return err
	}
	var midias []pgtype.UUID
	err = e.gravar(ctx, cursor, func(tx pgx.Tx) error {
		if _, err := travarLinha(ctx, tx, e.tenant, id); errors.Is(err, ErrNaoEncontrada) {
			return nil // apagada no NM enquanto a conversa era lida
		} else if err != nil {
			return err
		}
		if err := e.gravarComentarios(ctx, tx, id, c); err != nil {
			return err
		}
		var err error
		midias, err = e.gravarAnexos(ctx, tx, l, id, t, c.anexos)
		return err
	})
	if err != nil {
		RemoverArquivos(ctx, e.arquivos, e.tenant, midias)
	}
	return err
}

// lerConversa busca os comentários, as respostas dos que têm e os anexos ainda não copiados.
func (e *execucao) lerConversa(ctx context.Context, t clickup.Tarefa) (conversaClickUp, error) {
	cs, err := e.lerComentarios(ctx, t)
	if err != nil {
		return conversaClickUp{}, err
	}
	c := conversaClickUp{tarefa: t, comentarios: cs, respostas: map[string][]clickup.Comentario{}}
	for _, cm := range cs {
		if cm.Respostas <= 0 {
			continue
		}
		if c.respostas[cm.ID], err = e.lerRespostas(ctx, t, cm.ID); err != nil {
			return conversaClickUp{}, err
		}
	}
	e.somarTotal("comentario", len(cs))
	c.anexos, err = e.baixarAnexos(ctx, t)
	return c, err
}

// gravarComentarios grava os comentários na ordem do ClickUp e as respostas com o pai.
func (e *execucao) gravarComentarios(ctx context.Context, tx pgx.Tx, tarefa pgtype.UUID, c conversaClickUp) error {
	porData := func(a, b clickup.Comentario) int { return cmp.Compare(a.Data, b.Data) }
	for _, cm := range slices.SortedStableFunc(slices.Values(c.comentarios), porData) {
		pai, err := e.gravarComentario(ctx, tx, tarefa, pgtype.UUID{}, cm, c.tarefa)
		if err != nil {
			return err
		}
		for _, r := range slices.SortedStableFunc(slices.Values(c.respostas[cm.ID]), porData) {
			if _, err := e.gravarComentario(ctx, tx, tarefa, pai, r, c.tarefa); err != nil {
				return err
			}
		}
	}
	return nil
}

func (e *execucao) gravarComentario(ctx context.Context, tx pgx.Tx, tarefa, pai pgtype.UUID, c clickup.Comentario, t clickup.Tarefa) (pgtype.UUID, error) {
	autor, comPar := e.equipe[emailChave(c.Autor.Email)]
	if !comPar {
		e.relatorio.semPar(pessoaSemPar{Nome: c.Autor.Nome, Email: c.Autor.Email})
	}
	inteiro := textoDoComentario(c, comPar)
	texto, _ := CortarRunas(inteiro, textoComentarioMax)
	r, err := db.New(tx).ImportarComentario(ctx, db.ImportarComentarioParams{TenantID: e.tenant, Fonte: FonteClickUp,
		IDExterno: c.ID, Texto: texto, TarefaID: tarefa, PaiID: pai, AutorID: autor,
		CriadoEm: horaOuAgora(c.Data), ImportacaoID: e.id})
	if errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, nil // apagado no NM: não volta
	}
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("importar comentário: %w", err)
	}
	e.contar("comentario", r.Criado)
	apontarCorte(e, falhaImportacao{Tipo: "comentario", IDExterno: c.ID, Nome: t.Nome, TarefaIDExterno: t.ID}, inteiro, textoComentarioMax)
	return r.ID, nil
}

// horaOuAgora é a data do ClickUp; sem data, agora.
func horaOuAgora(n clickup.Numero) pgtype.Timestamptz {
	if n <= 0 {
		return pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	}
	return pgtype.Timestamptz{Time: n.Hora(), Valid: true}
}
