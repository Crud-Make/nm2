package tarefa

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// janelaFatal é o "prazo fatal" do NM ONE: vencido ou em até 48 h (spec 049-B, item 10).
const janelaFatal = 48 * time.Hour

// Concluidas é quantas tarefas a pessoa concluiu no intervalo (spec 049-B, item 12).
type Concluidas struct {
	UsuarioID pgtype.UUID
	Total     int64
}

// ConcluidasPorPessoa conta (usuario zero: de todos) as concluídas em [de, ate) por quem concluiu, a mais produtiva primeiro.
func ConcluidasPorPessoa(ctx context.Context, b Banco, tenant, usuario pgtype.UUID, de, ate time.Time) ([]Concluidas, error) {
	linhas, err := db.New(b).ConcluidasPorPessoa(ctx, db.ConcluidasPorPessoaParams{
		TenantID: tenant, UsuarioID: usuario, De: pgtype.Timestamptz{Time: de, Valid: true}, Ate: pgtype.Timestamptz{Time: ate, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("concluídas por pessoa: %w", err)
	}
	out := make([]Concluidas, len(linhas))
	for i, l := range linhas {
		out[i] = Concluidas{UsuarioID: l.UsuarioID, Total: l.Total}
	}
	return out, nil
}
