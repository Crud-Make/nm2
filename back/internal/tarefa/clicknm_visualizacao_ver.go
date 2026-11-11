package tarefa

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// VerVisualizacao devolve a visualização pelo id, com o dono (spec 055, item 30; spec 055-I2: destino de
// painel_mencao). Privada de outra pessoa, de outro tenant ou de espaço privado sem acesso é 404.
func VerVisualizacao(ctx context.Context, b Banco, dn Donos, quem sessao.Identidade, id pgtype.UUID) (Visualizacao, error) {
	v, err := buscarVisualizacao(ctx, db.New(b), quem, id)
	if err != nil {
		return Visualizacao{}, err
	}
	return umaVisualizacao(ctx, dn, quem, v)
}
