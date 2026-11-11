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

// EdicaoComentario é o PATCH: texto e menções só pelo autor; atribuir e resolver por quem vê a tarefa.
type EdicaoComentario struct {
	Texto          pgtype.Text
	Mencionados    []pgtype.UUID // nil = não muda
	MudarAtribuido bool
	AtribuidoA     pgtype.UUID
	Resolvido      *bool
}

// EditarComentario aplica a edição; mudar menções, atribuição ou resolvido refaz o aviso da tarefa na Central.
func EditarComentario(ctx context.Context, b Transacional, d Donos, quem sessao.Identidade, id pgtype.UUID, e EdicaoComentario) (ComentarioTarefa, error) {
	c, err := comentarioVisivel(ctx, b, quem, id)
	if err != nil {
		return ComentarioTarefa{}, err
	}
	if (e.Texto.Valid || e.Mencionados != nil) && c.AutorID != quem.UsuarioID {
		return ComentarioTarefa{}, ErrSoAutor
	}
	if err := conferirEquipe(ctx, d, quem.TenantID, e.Mencionados, e.AtribuidoA); err != nil {
		return ComentarioTarefa{}, err
	}
	err = eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		if err := gravarEdicaoComentario(ctx, tx, quem, id, e); err != nil {
			return err
		}
		m := avisosAMexer{mencao: e.Mencionados != nil, atribuicao: e.MudarAtribuido || e.Resolvido != nil}
		if err := avisarComentario(ctx, tx, quem.TenantID, c.TarefaID, m); err != nil {
			return err
		}
		acesso, err := tarefaVisivel(ctx, tx, quem, c.TarefaID)
		if err != nil {
			return err
		}
		return avisarListaDaTarefa(ctx, tx, quem.TenantID, acesso)
	})
	if err != nil {
		return ComentarioTarefa{}, err
	}
	return verComentario(ctx, b, d, quem, id)
}

func gravarEdicaoComentario(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, id pgtype.UUID, e EdicaoComentario) error {
	q := db.New(tx)
	if e.Texto.Valid || e.Mencionados != nil {
		_, err := q.EditarComentario(ctx, db.EditarComentarioParams{Texto: e.Texto, Mencionados: e.Mencionados,
			TenantID: quem.TenantID, ID: id, AutorID: quem.UsuarioID})
		if err != nil {
			return fmt.Errorf("editar comentário: %w", err)
		}
	}
	if e.MudarAtribuido {
		if _, err := q.AtribuirComentario(ctx, db.AtribuirComentarioParams{AtribuidoA: e.AtribuidoA, TenantID: quem.TenantID, ID: id}); err != nil {
			return fmt.Errorf("atribuir comentário: %w", err)
		}
	}
	if e.Resolvido != nil {
		p := db.ResolverComentarioParams{Resolvido: *e.Resolvido, UsuarioID: quem.UsuarioID, TenantID: quem.TenantID, ID: id}
		if _, err := q.ResolverComentario(ctx, p); err != nil {
			return fmt.Errorf("resolver comentário: %w", err)
		}
	}
	return nil
}

type corpoEditarComentario struct {
	Texto       *string   `json:"texto"`
	Mencionados *[]string `json:"mencionados"`
	AtribuidoA  opcional  `json:"atribuidoA"`
	Resolvido   *bool     `json:"resolvido"`
}

// edicao confere o formato (400) e o texto (422).
func (c corpoEditarComentario) edicao() (EdicaoComentario, int) {
	e := EdicaoComentario{MudarAtribuido: c.AtribuidoA.presente, Resolvido: c.Resolvido}
	vazio := c.Texto == nil && c.Mencionados == nil && !c.AtribuidoA.presente && c.Resolvido == nil
	if vazio || !uuidOpcional(c.AtribuidoA.valor, &e.AtribuidoA) {
		return e, http.StatusBadRequest
	}
	if c.Mencionados != nil {
		ms, ok := uuidsUnicos(*c.Mencionados, mencionadosMax)
		if !ok {
			return e, http.StatusBadRequest
		}
		e.Mencionados = ms
	}
	if c.Texto != nil {
		if !textoComentarioValido(*c.Texto) {
			return e, http.StatusUnprocessableEntity
		}
		e.Texto = pgtype.Text{String: *c.Texto, Valid: true}
	}
	return e, 0
}

func editarComentarioHTTP(b Transacional, d Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := comentarioDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if _, err := comentarioVisivel(r.Context(), b, quem, id); err != nil {
			falharConversa(w, r, "ver comentário", err)
			return
		}
		var c corpoEditarComentario
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err)
			return
		}
		e, status := c.edicao()
		if status != 0 {
			sessao.Problema(w, status, "Dados do comentário inválidos")
			return
		}
		com, err := EditarComentario(r.Context(), b, d, quem, id, e)
		if err != nil {
			falharConversa(w, r, "editar comentário", err)
			return
		}
		responder(w, http.StatusOK, com)
	}
}
