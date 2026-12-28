package tarefa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// TituloOculto entra no lugar do título para o responsável sem acesso ao espaço privado: a linha, o prazo e a contagem
// ficam, porque um prazo fatal não pode sumir para quem responde por ele.
const TituloOculto = "Tarefa de espaço privado: peça acesso ao gestor"

// Ocultas devolve, das tarefas dadas, as que a pessoa não vê por serem de espaço privado (055-A1).
func Ocultas(ctx context.Context, b Banco, quem sessao.Identidade, ids []pgtype.UUID) (map[pgtype.UUID]bool, error) {
	if len(ids) == 0 || podeVerPrivado(quem.Papel) {
		return nil, nil
	}
	ocultas, err := db.New(b).TarefasOcultas(ctx, db.TarefasOcultasParams{TenantID: quem.TenantID, Ids: ids, UsuarioID: quem.UsuarioID})
	if err != nil {
		return nil, fmt.Errorf("tarefas ocultas: %w", err)
	}
	m := make(map[pgtype.UUID]bool, len(ocultas))
	for _, id := range ocultas {
		m[id] = true
	}
	return m, nil
}
