package tarefa

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// janelaFatal é o "prazo fatal" do NM ONE: vencido ou em até 48 h (spec 049-B, item 10).
const janelaFatal = 48 * time.Hour

// Fatal é uma tarefa não concluída com prazo vencido ou nas próximas 48 h.
type Fatal struct {
	ID            pgtype.UUID
	Titulo        string
	Prazo         time.Time
	Vencido       bool
	ResponsavelID pgtype.UUID
}

// PrazosFatais lista até 50 do tenant; responsavel zero traz as de todos (admin), senão só as dele.
func PrazosFatais(ctx context.Context, b Banco, tenant, responsavel pgtype.UUID, agora time.Time) ([]Fatal, error) {
	linhas, err := db.New(b).PrazosFatais(ctx, db.PrazosFataisParams{
		TenantID: tenant, ResponsavelID: responsavel, Limite: pgtype.Timestamptz{Time: agora.Add(janelaFatal), Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("prazos fatais: %w", err)
	}
	out := make([]Fatal, len(linhas))
	for i, l := range linhas {
		out[i] = Fatal{ID: l.ID, Titulo: l.Descricao, Prazo: l.Prazo.Time, Vencido: l.Prazo.Time.Before(agora), ResponsavelID: l.ResponsavelID}
	}
	return out, nil
}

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
