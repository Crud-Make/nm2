package tarefa

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// ErrPedidoInvalido é o pedido do agente fora da regra: origem de pessoa, sem chave, sem motivo ou com dado inválido.
var ErrPedidoInvalido = errors.New("pedido de tarefa do agente inválido")

// ErrForaDoExpediente é o evento do agente fora do horário de atendimento (spec 051, Agente integrado); é um
// ErrPedidoInvalido, e nada é gravado.
var ErrForaDoExpediente = fmt.Errorf("%w: fora do horário de atendimento", ErrPedidoInvalido)

// ErrSemExpediente é o pedido com hora sem a conferência do expediente ligada: erro de quem chama, não do horário.
var ErrSemExpediente = fmt.Errorf("%w: conferência do expediente não ligada", ErrPedidoInvalido)

// Expediente confere o horário de atendimento do escritório; a agenda (spec 047) é a dona e implementa.
type Expediente interface {
	NoExpediente(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, inicio time.Time, duracaoMin int) (bool, error)
}

// Pedido é a tarefa que um agente cria por regra escrita (spec 045, itens 6 e 12); ChaveOrigem identifica o fato.
type Pedido struct {
	Origem, ChaveOrigem, Motivo string
	Descricao, Prioridade       string
	ResponsavelID               pgtype.UUID
	Prazo                       pgtype.Timestamptz
	Vinculos
	Evento
	// Expediente é obrigatório quando o Evento tem início: sem ele, o pedido com hora é recusado.
	Expediente Expediente
}

// CriarPeloAgente grava a tarefa do agente na transação de quem chamou (o assinante do barramento, 045-B).
// A mesma chave devolve a tarefa existente com criada = false, de qualquer agente: a chave é do fato (prazo:<id>
// vem do prazo criado, do prazo vencendo e da R2 aprovada), então evento repetido nunca duplica (cenário 17).
// Os ids vêm do fato do próprio tenant; a FK composta recusa o de outro escritório.
func CriarPeloAgente(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, p Pedido) (id pgtype.UUID, criada bool, err error) {
	p.normalizar()
	if !origensDeAgente[p.Origem] || p.ChaveOrigem == "" || p.Motivo == "" || temNUL(p.Motivo) || temNUL(p.ChaveOrigem) || descricaoInvalida(p.Descricao) != "" ||
		!prioridades[p.Prioridade] || !eventoDoAgente(p.Evento) {
		return pgtype.UUID{}, false, ErrPedidoInvalido
	}
	if err = noExpediente(ctx, tx, tenant, p); err != nil {
		return pgtype.UUID{}, false, err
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

// normalizar apara os textos e põe os padrões: prioridade média e 30 min quando há início (spec 051, decisão 2).
func (p *Pedido) normalizar() {
	p.Descricao, p.Motivo, p.ChaveOrigem = strings.TrimSpace(p.Descricao), strings.TrimSpace(p.Motivo), strings.TrimSpace(p.ChaveOrigem)
	if p.Prioridade == "" {
		p.Prioridade = "media"
	}
	if p.Inicio.Valid && !p.DuracaoMin.Valid {
		p.DuracaoMin = pgtype.Int4{Int32: duracaoPadrao, Valid: true}
	}
}

// noExpediente recusa o evento com início fora do horário de atendimento.
func noExpediente(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, p Pedido) error {
	if !p.Inicio.Valid {
		return nil
	}
	if p.Expediente == nil {
		return ErrSemExpediente
	}
	cabe, err := p.Expediente.NoExpediente(ctx, tx, tenant, p.Inicio.Time, int(p.DuracaoMin.Int32))
	if err != nil {
		return fmt.Errorf("conferir expediente: %w", err)
	}
	if !cabe {
		return ErrForaDoExpediente
	}
	return nil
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
