package tarefa

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// EditarComentarioPainel troca o texto do comentário do autor e grava editadoEm; de outro autor, de outro tenant ou
// inexistente é 404 (a regra de "não é seu" da A1). As menções não mudam no PATCH, então o aviso fica como está.
func EditarComentarioPainel(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID, texto string) (ComentarioPainel, error) {
	l, err := db.New(b).EditarComentarioPainel(ctx, db.EditarComentarioPainelParams{TenantID: quem.TenantID, ID: id,
		AutorID: quem.UsuarioID, Texto: texto})
	if errors.Is(err, pgx.ErrNoRows) {
		return ComentarioPainel{}, ErrComentarioNaoEncontrado
	}
	if err != nil {
		return ComentarioPainel{}, fmt.Errorf("editar comentário do painel: %w", err)
	}
	return comentarioPainelDe(db.ComentariosDoPainelRow(l)), nil
}

func editarComentarioPainelHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := comentarioDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if _, err := comentarioPainelDoAutor(r.Context(), b, quem, id); err != nil {
			falharConversa(w, r, "ver comentário do painel", err)
			return
		}
		var c struct {
			Texto *string `json:"texto"`
		}
		if err := lerCorpo(r, &c); err != nil || c.Texto == nil {
			recusarCorpo(w, err)
			return
		}
		if !textoComentarioValido(*c.Texto) {
			sessao.Problema(w, http.StatusUnprocessableEntity, "Comentário deve ter de 1 a 10000 caracteres")
			return
		}
		com, err := EditarComentarioPainel(r.Context(), b, quem, id, *c.Texto)
		if err != nil {
			falharConversa(w, r, "editar comentário do painel", err)
			return
		}
		responder(w, http.StatusOK, com)
	}
}
