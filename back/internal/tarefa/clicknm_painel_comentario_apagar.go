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

// ApagarComentarioPainel apaga o comentário do autor (de outro autor, de outro tenant ou inexistente é 404) e, se ele
// mencionava alguém, refaz o aviso de menção do painel na mesma transação.
func ApagarComentarioPainel(ctx context.Context, b Transacional, d Donos, quem sessao.Identidade, id pgtype.UUID) error {
	c, err := comentarioPainelDoAutor(ctx, b, quem, id)
	if err != nil {
		return err
	}
	return eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		n, err := db.New(tx).ApagarComentarioPainel(ctx, db.ApagarComentarioPainelParams{TenantID: quem.TenantID, ID: id,
			AutorID: quem.UsuarioID})
		if err != nil {
			return fmt.Errorf("apagar comentário do painel: %w", err)
		}
		if n == 0 {
			return ErrComentarioNaoEncontrado
		}
		if len(c.Mencionados) == 0 {
			return nil
		}
		return avisarMencaoPainel(ctx, tx, d, quem, c.VisualizacaoID)
	})
}

func apagarComentarioPainelHTTP(b Transacional, d Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := comentarioDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if err := ApagarComentarioPainel(r.Context(), b, d, quem, id); err != nil {
			falharConversa(w, r, "apagar comentário do painel", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
