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
	Evento
}

// CriarPeloAgente grava a tarefa do agente na transação de quem chamou (o assinante do barramento, 045-B).
// A mesma chave devolve a tarefa existente com criada = false, de qualquer agente: a chave é do fato (prazo:<id>
// vem do prazo criado, do prazo vencendo e da R2 aprovada), então evento repetido nunca duplica (cenário 17).
// Os ids vêm do fato do próprio tenant; a FK composta recusa o de outro escritório.
func CriarPeloAgente(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, p Pedido) (id pgtype.UUID, criada bool, err error) {
	p.Descricao, p.Motivo, p.ChaveOrigem = strings.TrimSpace(p.Descricao), strings.TrimSpace(p.Motivo), strings.TrimSpace(p.ChaveOrigem)
	if p.Prioridade == "" {
		p.Prioridade = "media"
	}
	if !origensDeAgente[p.Origem] || p.ChaveOrigem == "" || p.Motivo == "" || temNUL(p.Motivo) || temNUL(p.ChaveOrigem) || descricaoInvalida(p.Descricao) != "" ||
		!prioridades[p.Prioridade] || !eventoDoAgente(p.Evento) {
		return pgtype.UUID{}, false, ErrPedidoInvalido
	}
	if id, err = doFato(ctx, tx, tenant, p.ChaveOrigem); err != nil || id.Valid {
		return id, false, err
	}
	g := db.CriarTarefaParams{
		TenantID: tenant, Descricao: p.Descricao, ResponsavelID: p.ResponsavelID, Prioridade: p.Prioridade, Prazo: p.Prazo,
		ClienteID: p.ClienteID, ProcessoID: p.ProcessoID, AudienciaID: p.AudienciaID, MovimentacaoID: p.MovimentacaoID,
		Origem: p.Origem, Motivo: textoOuNulo(p.Motivo), ChaveOrigem: textoOuNulo(p.ChaveOrigem),
	}
	comEvento(&g, p.Evento)
	id, criada, err = gravar(ctx, tx, g)
	if err != nil {
		return pgtype.UUID{}, false, fmt.Errorf("tarefa do agente: %w", err)
	}
	return id, criada, nil
}

// doFato trava a chave no tenant até o fim da transação e devolve a tarefa de agente que já cuida do fato (inválido
// se nenhuma): dois assinantes do mesmo fato ao mesmo tempo não criam duas.
func doFato(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, chave string) (pgtype.UUID, error) {
	q := db.New(tx)
	if err := q.TravarChave(ctx, tenant.String()+"|"+chave); err != nil {
		return pgtype.UUID{}, fmt.Errorf("travar fato da tarefa: %w", err)
	}
	id, err := q.TarefaDoAgentePorChave(ctx, db.TarefaDoAgentePorChaveParams{TenantID: tenant, Chave: textoOuNulo(chave)})
	if errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, nil
	}
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("tarefa do fato: %w", err)
	}
	return id, nil
}
