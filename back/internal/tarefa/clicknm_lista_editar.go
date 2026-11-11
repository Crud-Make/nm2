package tarefa

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

const (
	tituloTrocaDeStatus  = "Mover a lista muda os status dela"
	detalheTrocaDeStatus = "A lista tem tarefas e herda os status da pasta: ajuste os status antes de trocá-la de pasta"
)

// EditarLista muda nome, cor, pasta (no mesmo espaço) e posição. Mudar de pasta sem próprios que troca o dono dos
// status com tarefa na lista é 409: os status dela deixariam de valer.
func EditarLista(ctx context.Context, b Transacional, quem sessao.Identidade, id pgtype.UUID, c corpoLista) (ListaClickNM, error) {
	var espaco pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		// a troca de pasta conta as tarefas da lista: nenhuma entra por um lugar no meio
		if err := travarArvore(ctx, q, quem.TenantID); err != nil {
			return err
		}
		l, err := listaVisivel(ctx, q, quem, id)
		if err != nil {
			return err
		}
		espaco = l.EspacoID
		p, err := edicaoLista(ctx, q, quem, l, c)
		if err != nil {
			return err
		}
		if _, err := q.EditarLista(ctx, p); err != nil {
			return fmt.Errorf("editar lista: %w", err)
		}
		return avisarClickNM(ctx, q, quem.TenantID, espaco, id)
	})
	if err != nil {
		return ListaClickNM{}, err
	}
	return listaUnica(ctx, db.New(b), quem, espaco, id)
}

func edicaoLista(ctx context.Context, q *db.Queries, quem sessao.Identidade, l db.BuscarListaRow, c corpoLista) (db.EditarListaParams, error) {
	p := db.EditarListaParams{TenantID: quem.TenantID, ID: l.ID, Nome: textoDe(c.Nome), Cor: textoDe(c.Cor), EspacoID: l.EspacoID, PastaID: l.PastaID}
	mudar, pasta, _ := c.pasta()
	if mudar && pasta != l.PastaID {
		if err := trocaDePasta(ctx, q, quem, l, pasta); err != nil {
			return p, err
		}
		p.MudarLugar, p.PastaID = true, pasta
	}
	switch {
	case c.Posicao != nil:
		ordem, err := ordemLista(ctx, q, quem.TenantID, l.EspacoID, p.PastaID, l.ID, *c.Posicao)
		if err != nil {
			return p, err
		}
		p.Ordem = pgtype.Text{String: ordem, Valid: true}
	case p.MudarLugar:
		ordem, err := ordemNoFimLista(ctx, q, quem.TenantID, l.EspacoID, p.PastaID)
		if err != nil {
			return p, err
		}
		p.Ordem = pgtype.Text{String: ordem, Valid: true}
	}
	return p, nil
}

// trocaDePasta confere a pasta nova e recusa a troca que mudaria os status em vigor de uma lista com tarefas.
func trocaDePasta(ctx context.Context, q *db.Queries, quem sessao.Identidade, l db.BuscarListaRow, pasta pgtype.UUID) error {
	if err := pastaDoEspaco(ctx, q, quem, l.EspacoID, pasta); err != nil {
		return err
	}
	if l.StatusProprios {
		return nil
	}
	novaPropria := false
	if pasta.Valid {
		p, err := pastaVisivel(ctx, q, quem, pasta)
		if err != nil {
			return err
		}
		novaPropria = p.StatusProprios
	}
	if !l.PastaPropria && !novaPropria {
		return nil
	}
	n, err := q.ContarTarefasDaLista(ctx, db.ContarTarefasDaListaParams{TenantID: quem.TenantID, ListaID: l.ID})
	if err != nil {
		return fmt.Errorf("contar tarefas da lista: %w", err)
	}
	if len(n) > 0 {
		return &ErrRegraClickNM{Status: http.StatusConflict, Titulo: tituloTrocaDeStatus, Detalhe: detalheTrocaDeStatus}
	}
	return nil
}

func editarListaHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := noVisivel(w, r, b, noLista)
		if !ok {
			return
		}
		var c corpoLista
		err := lerCorpo(r, &c)
		_, _, pastaOk := c.pasta()
		if err != nil || c.EspacoID != nil || c.ModeloEstruturaID != nil || !pastaOk || (c.Nome == nil && c.Cor == nil && c.PastaID == nil && c.Posicao == nil) {
			recusarCorpo(w, err)
			return
		}
		if t := conferirNomeCor(c.Nome, c.Cor); t != "" {
			sessao.Problema(w, http.StatusUnprocessableEntity, t)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		l, err := EditarLista(r.Context(), b, quem, id, c)
		if err != nil {
			falharClickNM(w, r, "editar lista", err)
			return
		}
		responder(w, http.StatusOK, l)
	}
}
