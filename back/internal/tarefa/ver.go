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

// Ver devolve a tarefa do tenant; de outro escritório é ErrNaoEncontrada.
func Ver(ctx context.Context, b Banco, tenant, id pgtype.UUID) (Tarefa, error) {
	l, err := db.New(b).BuscarTarefa(ctx, db.BuscarTarefaParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return Tarefa{}, ErrNaoEncontrada
	}
	if err != nil {
		return Tarefa{}, fmt.Errorf("ver tarefa: %w", err)
	}
	ts := []Tarefa{tarefaDe(l)}
	if err := completar(ctx, b, tenant, ts); err != nil {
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
		tenant, _ := sessao.TenantID(r.Context())
		t, err := Ver(r.Context(), b, tenant, id)
		if err != nil {
			falhar(w, r, "ver tarefa", err)
			return
		}
		responder(w, http.StatusOK, t)
	}
}
