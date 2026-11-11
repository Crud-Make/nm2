package tarefa

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// emojisDaReacao são os 7 do chat (0081); o CHECK da 0135 repete.
var emojisDaReacao = []string{"👍", "❤️", "😂", "👏", "⚠️", "✅", "👀"}

// ReagirComentario põe (tirar=false) ou tira a reação de quem pediu; repetir não muda nada. Devolve o comentário.
func ReagirComentario(ctx context.Context, b Transacional, d Donos, quem sessao.Identidade, id pgtype.UUID, emoji string, tirar bool) (ComentarioTarefa, error) {
	c, err := comentarioVisivel(ctx, b, quem, id)
	if err != nil {
		return ComentarioTarefa{}, err
	}
	if !slices.Contains(emojisDaReacao, emoji) {
		return ComentarioTarefa{}, recusaDoCampo("Reação fora das 7 do chat", "emoji")
	}
	err = eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		var mudou int64
		var err error
		if tirar {
			mudou, err = q.TirarReacao(ctx, db.TirarReacaoParams{TenantID: quem.TenantID, ComentarioID: id, UsuarioID: quem.UsuarioID, Emoji: emoji})
		} else {
			mudou, err = q.ReagirComentario(ctx, db.ReagirComentarioParams{TenantID: quem.TenantID, ComentarioID: id, UsuarioID: quem.UsuarioID, Emoji: emoji})
		}
		if err != nil {
			return fmt.Errorf("gravar reação: %w", err)
		}
		if mudou == 0 {
			return nil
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

func reagirComentarioHTTP(b Transacional, d Donos, tirar bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := comentarioDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		c, err := ReagirComentario(r.Context(), b, d, quem, id, r.PathValue("emoji"), tirar)
		if err != nil {
			falharConversa(w, r, "reagir ao comentário", err)
			return
		}
		responder(w, http.StatusOK, c)
	}
}
