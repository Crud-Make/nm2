package tarefa

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// tarefaVisivel é a regra do espaço privado (055-A1) em toda rota da tarefa: inexistente, de outro tenant ou em espaço
// privado de que a pessoa não é membro (nem admin ou gestor) é ErrNaoEncontrada, para não revelar que existe.
func tarefaVisivel(ctx context.Context, b Banco, quem sessao.Identidade, tarefa pgtype.UUID) (db.AcessoDaTarefaRow, error) {
	a, err := db.New(b).AcessoDaTarefa(ctx, db.AcessoDaTarefaParams{UsuarioID: quem.UsuarioID, TenantID: quem.TenantID, ID: tarefa})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !visivel(quem, a.EspacoPrivado, a.Membro)) {
		return a, ErrNaoEncontrada
	}
	if err != nil {
		return a, fmt.Errorf("acesso da tarefa: %w", err)
	}
	return a, nil
}
