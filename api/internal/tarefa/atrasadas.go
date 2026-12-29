package tarefa

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// TarefaAtrasada é uma tarefa não concluída com prazo (ou, sem prazo, início) já passado.
type TarefaAtrasada struct {
	ID            pgtype.UUID
	Descricao     string
	ResponsavelID pgtype.UUID
	Vencida       time.Time
}

// Atrasadas lista as tarefas atrasadas que quem lê vê, a mais vencida primeiro (rodada e voz do Caco, spec 078); sem
// pessoa nem papel, a de espaço privado fica de fora.
func Atrasadas(ctx context.Context, b Banco, quem sessao.Identidade, limite int32) ([]TarefaAtrasada, error) {
	linhas, err := db.New(b).TarefasAtrasadas(ctx, db.TarefasAtrasadasParams{TenantID: quem.TenantID,
		VePrivado: PodeVerPrivado(quem.Papel), UsuarioID: quem.UsuarioID, Limite: limite})
	if err != nil {
		return nil, fmt.Errorf("listar tarefas atrasadas: %w", err)
	}
	ts := make([]TarefaAtrasada, len(linhas))
	for i, l := range linhas {
		ts[i] = TarefaAtrasada{ID: l.ID, Descricao: l.Descricao, ResponsavelID: l.ResponsavelID, Vencida: l.Vencida.Time}
	}
	return ts, nil
}
