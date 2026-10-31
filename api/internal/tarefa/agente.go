package tarefa

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// ErrPedidoInvalido é o pedido do agente fora da regra: origem de pessoa, sem chave, sem motivo ou com dado inválido.
var ErrPedidoInvalido = errors.New("pedido de tarefa do agente inválido")

// Pedido é a tarefa que um agente cria por regra escrita (spec 045, itens 6 e 12); ChaveOrigem identifica o fato.
type Pedido struct {
	Origem, ChaveOrigem, Motivo string
	Descricao, Prioridade       string
	ResponsavelID               pgtype.UUID
	Prazo                       pgtype.Timestamptz
	Vinculos
}

// CriarPeloAgente grava a tarefa do agente na transação de quem chamou (o assinante do barramento, 045-B).
// A mesma (origem, chave) devolve a tarefa existente com criada = false: evento repetido nunca duplica (cenário 17).
// Os ids vêm do fato do próprio tenant; a FK composta recusa o de outro escritório.
func CriarPeloAgente(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, p Pedido) (id pgtype.UUID, criada bool, err error) {
	p.Descricao, p.Motivo, p.ChaveOrigem = strings.TrimSpace(p.Descricao), strings.TrimSpace(p.Motivo), strings.TrimSpace(p.ChaveOrigem)
	if p.Prioridade == "" {
		p.Prioridade = "media"
	}
	if !origensDeAgente[p.Origem] || p.ChaveOrigem == "" || p.Motivo == "" || temNUL(p.Motivo) || temNUL(p.ChaveOrigem) || descricaoInvalida(p.Descricao) != "" ||
		!prioridades[p.Prioridade] {
		return pgtype.UUID{}, false, ErrPedidoInvalido
	}
	id, criada, err = gravar(ctx, tx, db.CriarTarefaParams{
		TenantID: tenant, Descricao: p.Descricao, ResponsavelID: p.ResponsavelID, Prioridade: p.Prioridade, Prazo: p.Prazo,
		ClienteID: p.ClienteID, ProcessoID: p.ProcessoID, AudienciaID: p.AudienciaID, MovimentacaoID: p.MovimentacaoID,
		Origem: p.Origem, Motivo: textoOuNulo(p.Motivo), ChaveOrigem: textoOuNulo(p.ChaveOrigem),
	})
	if err != nil {
		return pgtype.UUID{}, false, fmt.Errorf("tarefa do agente: %w", err)
	}
	return id, criada, nil
}
