package docliente

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// ItemAberto é um item de checklist por fazer; DentroDe é o item de que ele faz parte, vazio no de fora.
type ItemAberto struct {
	TarefaID          pgtype.UUID
	Tarefa, Checklist string
	DentroDe, Texto   string
	Responsavel       string
}

// ItensAbertos devolve até teto itens de checklist por fazer das tarefas abertas do cliente, com o total (spec 116, item 12). A
// tarefa de espaço privado que a pessoa não vê não entra nem no total.
func ItensAbertos(ctx context.Context, b tarefa.Banco, quem sessao.Identidade, cliente pgtype.UUID, teto int32) ([]ItemAberto, int, error) {
	linhas, err := db.New(b).ItensAbertosDoCliente(ctx, db.ItensAbertosDoClienteParams{TenantID: quem.TenantID, ClienteID: cliente,
		VePrivado: tarefa.PodeVerPrivado(quem.Papel), UsuarioID: quem.UsuarioID, Teto: teto})
	if err != nil {
		return nil, 0, fmt.Errorf("itens de checklist do cliente: %w", err)
	}
	total, is := 0, make([]ItemAberto, len(linhas))
	for i, l := range linhas {
		total = int(l.Total)
		is[i] = ItemAberto{TarefaID: l.TarefaID, Tarefa: l.Tarefa, Checklist: l.Checklist, DentroDe: l.DentroDe, Texto: l.Texto,
			Responsavel: l.Responsavel}
	}
	return is, total, nil
}
