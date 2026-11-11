package tarefa

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Apagar remove a tarefa e, em cascata, as observações; de outro escritório é ErrNaoEncontrada.
func Apagar(ctx context.Context, b Banco, tenant, id pgtype.UUID) error {
	n, err := db.New(b).ApagarTarefa(ctx, db.ApagarTarefaParams{TenantID: tenant, ID: id})
	if err != nil {
		return fmt.Errorf("apagar tarefa: %w", err)
	}
	if n == 0 {
		return ErrNaoEncontrada
	}
	return nil
}

func apagarHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := tarefaDoCaminho(w, r, b)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		if err := Apagar(r.Context(), b, tenant, id); err != nil {
			falhar(w, r, "apagar tarefa", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
