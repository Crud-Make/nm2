package tarefa

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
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

// ConferirVisivel aplica a regra do espaço privado para quem lê ou mexe na tarefa fora deste módulo (o Caco no chat):
// a que a pessoa não vê é ErrNaoEncontrada, igual à que não existe.
func ConferirVisivel(ctx context.Context, b Banco, quem sessao.Identidade, tarefa pgtype.UUID) error {
	_, err := tarefaVisivel(ctx, b, quem, tarefa)
	return err
}
