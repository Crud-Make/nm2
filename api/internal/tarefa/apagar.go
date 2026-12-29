package tarefa

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Apagar remove a tarefa e, em cascata, as observações e as subtarefas; de outro escritório é ErrNaoEncontrada. A
// subtarefa de espaço privado que quem apaga não vê fica, sem mãe e com a árvore dela. Quem só com o tenant (o
// Desfazer) não vê nenhum.
func Apagar(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID) error {
	n, err := db.New(b).ApagarTarefa(ctx, db.ApagarTarefaParams{TenantID: quem.TenantID, ID: id,
		VePrivado: PodeVerPrivado(quem.Papel), UsuarioID: quem.UsuarioID})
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
		quem, _ := sessao.Ler(r.Context())
		if err := Apagar(r.Context(), b, quem, id); err != nil {
			falhar(w, r, "apagar tarefa", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
