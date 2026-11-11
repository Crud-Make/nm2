package tarefa

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// comentariosMax é o lista-max do GET de comentários.
const comentariosMax = 200

// ListarComentarios devolve os comentários de cima, mais antigos primeiro, com quantas respostas cada um tem; com pai,
// só as respostas dele (pai de outra tarefa é 404).
func ListarComentarios(ctx context.Context, b Banco, d Donos, quem sessao.Identidade, tarefa, pai pgtype.UUID) ([]ComentarioTarefa, error) {
	if _, err := tarefaVisivel(ctx, b, quem, tarefa); err != nil {
		return nil, err
	}
	ls, err := linhasDosComentarios(ctx, b, quem, tarefa, pai)
	if err != nil {
		return nil, err
	}
	e, err := carregarExtras(ctx, b, d, quem.TenantID, tarefa, ls)
	if err != nil {
		return nil, err
	}
	respostas := map[pgtype.UUID]int{}
	for _, l := range ls {
		if l.PaiID.Valid {
			respostas[l.PaiID]++
		}
	}
	cs := []ComentarioTarefa{}
	for _, l := range ls {
		if pai.Valid == l.PaiID.Valid && len(cs) < comentariosMax {
			c := e.comentario(tarefa, l)
			if !pai.Valid {
				n := respostas[l.ID]
				c.Respostas = &n
			}
			cs = append(cs, c)
		}
	}
	return cs, nil
}

func linhasDosComentarios(ctx context.Context, b Banco, quem sessao.Identidade, tarefa, pai pgtype.UUID) ([]db.ComentariosDaTarefaRow, error) {
	q := db.New(b)
	if !pai.Valid {
		ls, err := q.ComentariosDaTarefa(ctx, db.ComentariosDaTarefaParams{TenantID: quem.TenantID, TarefaID: tarefa})
		if err != nil {
			return nil, fmt.Errorf("comentários da tarefa: %w", err)
		}
		return ls, nil
	}
	p, err := comentarioVisivel(ctx, b, quem, pai)
	if err != nil {
		return nil, err
	}
	if p.TarefaID != tarefa {
		return nil, ErrComentarioNaoEncontrado
	}
	rs, err := q.RespostasDoComentario(ctx, db.RespostasDoComentarioParams{TenantID: quem.TenantID, PaiID: pai})
	if err != nil {
		return nil, fmt.Errorf("respostas do comentário: %w", err)
	}
	ls := make([]db.ComentariosDaTarefaRow, 0, len(rs))
	for _, r := range rs {
		ls = append(ls, db.ComentariosDaTarefaRow(r))
	}
	return ls, nil
}

func listarComentariosHTTP(b Banco, d Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r)
		if !ok {
			return
		}
		var pai pgtype.UUID
		if s := r.URL.Query().Get("paiId"); s != "" && pai.Scan(s) != nil {
			sessao.Problema(w, http.StatusNotFound, tituloComentarioNaoEncontrado)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		cs, err := ListarComentarios(r.Context(), b, d, quem, id, pai)
		if err != nil {
			falharConversa(w, r, "listar comentários", err)
			return
		}
		responder(w, http.StatusOK, map[string][]ComentarioTarefa{"itens": cs})
	}
}
