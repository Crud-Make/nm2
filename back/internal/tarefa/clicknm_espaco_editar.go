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

// EditarEspaco muda os campos dados, troca os membros (se vieram) e move o espaço (se veio posição).
func EditarEspaco(ctx context.Context, b Transacional, quem sessao.Identidade, id pgtype.UUID, c corpoEspaco) (EspacoClickNM, error) {
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		return gravarEdicaoEspaco(ctx, db.New(tx), quem, id, c)
	})
	if err != nil {
		return EspacoClickNM{}, err
	}
	return espacoUnico(ctx, db.New(b), quem, id)
}

func gravarEdicaoEspaco(ctx context.Context, q *db.Queries, quem sessao.Identidade, id pgtype.UUID, c corpoEspaco) error {
	if _, err := espacoVisivel(ctx, q, quem, id); err != nil {
		return err
	}
	p := db.EditarEspacoParams{
		TenantID: quem.TenantID, ID: id, Nome: textoDe(c.Nome), Cor: textoDe(c.Cor),
		MudarIcone: c.Icone != nil, Icone: textoDe(c.Icone),
	}
	if c.Privado != nil {
		p.Privado = pgtype.Bool{Bool: *c.Privado, Valid: true}
	}
	if c.Posicao != nil {
		ordem, err := ordemEspaco(ctx, q, quem.TenantID, id, *c.Posicao)
		if err != nil {
			return err
		}
		p.Ordem = pgtype.Text{String: ordem, Valid: true}
	}
	if _, err := q.EditarEspaco(ctx, p); err != nil {
		return fmt.Errorf("editar espaço: %w", err)
	}
	if c.Membros != nil {
		if err := trocarMembros(ctx, q, quem.TenantID, id, c.Membros, pgtype.UUID{}); err != nil {
			return err
		}
	}
	return avisarClickNM(ctx, q, quem.TenantID, id, pgtype.UUID{})
}

func editarEspacoHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := noVisivel(w, r, b, noEspaco)
		if !ok {
			return
		}
		var c corpoEspaco
		if err := lerCorpo(r, &c); err != nil || c.ModeloStatusID != nil || c.ModeloEstruturaID != nil || c.vazio() {
			recusarCorpo(w, err)
			return
		}
		if t := c.conferir(); t != "" {
			sessao.Problema(w, http.StatusUnprocessableEntity, t)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		e, err := EditarEspaco(r.Context(), b, quem, id, c)
		if err != nil {
			falharClickNM(w, r, "editar espaço", err)
			return
		}
		responder(w, http.StatusOK, e)
	}
}

// vazio acusa o corpo sem campo nenhum (minProperties: 1).
func (c corpoEspaco) vazio() bool {
	return c.Nome == nil && c.Cor == nil && c.Icone == nil && c.Privado == nil && c.Membros == nil && c.Posicao == nil
}
