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

// EditarPasta muda nome, cor e a posição dentro do espaço.
func EditarPasta(ctx context.Context, b Transacional, quem sessao.Identidade, id pgtype.UUID, c corpoPasta) (PastaClickNM, error) {
	var espaco pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		p, err := pastaVisivel(ctx, q, quem, id)
		if err != nil {
			return err
		}
		espaco = p.EspacoID
		e := db.EditarPastaParams{TenantID: quem.TenantID, ID: id, Nome: textoDe(c.Nome), Cor: textoDe(c.Cor)}
		if c.Posicao != nil {
			ordem, err := ordemPasta(ctx, q, quem.TenantID, espaco, id, *c.Posicao)
			if err != nil {
				return err
			}
			e.Ordem = pgtype.Text{String: ordem, Valid: true}
		}
		if _, err := q.EditarPasta(ctx, e); err != nil {
			return fmt.Errorf("editar pasta: %w", err)
		}
		return avisarClickNM(ctx, q, quem.TenantID, espaco, pgtype.UUID{})
	})
	if err != nil {
		return PastaClickNM{}, err
	}
	return pastaUnica(ctx, db.New(b), quem, espaco, id)
}

func editarPastaHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := noVisivel(w, r, b, noPasta)
		if !ok {
			return
		}
		c, ok := lerCorpoPasta(w, r, false)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		p, err := EditarPasta(r.Context(), b, quem, id, c)
		if err != nil {
			falharClickNM(w, r, "editar pasta", err)
			return
		}
		responder(w, http.StatusOK, p)
	}
}
