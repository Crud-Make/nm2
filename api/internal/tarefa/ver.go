package tarefa

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Ver devolve a tarefa do tenant como o sistema a lê; de outro escritório é ErrNaoEncontrada.
func Ver(ctx context.Context, b Banco, tenant, id pgtype.UUID) (Tarefa, error) {
	return verComo(ctx, b, IdentidadeDoAgente(tenant), id)
}

// verComo é o Ver com a contagem de subtarefas só das que a pessoa vê; o acesso à própria tarefa é da TarefaVisivel.
func verComo(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID) (Tarefa, error) {
	l, err := db.New(b).BuscarTarefa(ctx, db.BuscarTarefaParams{TenantID: quem.TenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return Tarefa{}, ErrNaoEncontrada
	}
	if err != nil {
		return Tarefa{}, fmt.Errorf("ver tarefa: %w", err)
	}
	ts := []Tarefa{tarefaDe(l)}
	if err := completar(ctx, b, quem, ts); err != nil {
		return Tarefa{}, err
	}
	return ts[0], nil
}

func verHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := tarefaDoCaminho(w, r, b)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		t, err := verComo(r.Context(), b, quem, id)
		if err != nil {
			falhar(w, r, "ver tarefa", err)
			return
		}
		Responder(w, http.StatusOK, t)
	}
}
