package tarefa

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// ListarComentariosPainel devolve até 50 comentários do painel, do mais novo para o mais velho; antesDe é o id do
// mais antigo já visto (cursor que não é deste painel devolve vazio).
func ListarComentariosPainel(ctx context.Context, b Banco, quem sessao.Identidade, painel, antesDe pgtype.UUID) ([]ComentarioPainel, error) {
	q := db.New(b)
	if _, err := painelVisivel(ctx, q, quem, painel); err != nil {
		return nil, err
	}
	ls, err := q.ComentariosDoPainel(ctx, db.ComentariosDoPainelParams{TenantID: quem.TenantID, VisualizacaoID: painel,
		UsuarioID: quem.UsuarioID, AntesDe: antesDe})
	if err != nil {
		return nil, fmt.Errorf("comentários do painel: %w", err)
	}
	cs := make([]ComentarioPainel, 0, len(ls))
	for _, l := range ls {
		cs = append(cs, comentarioPainelDe(l))
	}
	return cs, nil
}

func listarComentariosPainelHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := noDoCaminho(w, r)
		if !ok {
			return
		}
		var antesDe pgtype.UUID
		if s := r.URL.Query().Get("antesDe"); s != "" && antesDe.Scan(s) != nil {
			sessao.Problema(w, http.StatusNotFound, tituloComentarioNaoEncontrado)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		cs, err := ListarComentariosPainel(r.Context(), b, quem, id, antesDe)
		if err != nil {
			falharConversa(w, r, "listar comentários do painel", err)
			return
		}
		responder(w, http.StatusOK, map[string][]ComentarioPainel{"itens": cs})
	}
}
