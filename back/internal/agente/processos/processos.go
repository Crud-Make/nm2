// Package processos é o agente de Processos (spec 045-C, itens 13 e 14): acompanha processo parado e prazo vencendo
// e abre ou adianta a tarefa. Sem IA; cada tarefa leva a origem agente_processos, o motivo e a chave do fato.
package processos

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/processo"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// Nomes dos assinantes: com o id do evento, a chave de idempotência da entrega (spec 043, cenário 11).
const (
	AssinanteParado   = "agente_processos.parado"
	AssinanteVencendo = "agente_processos.vencendo"
)

// prioridadeDoAviso: 3 dias úteis antes pede alta; no dia (ou vencido), urgente.
var prioridadeDoAviso = map[string]string{processo.VencendoAntes: "alta", processo.VencendoNoDia: "urgente"}

// Agente lê o módulo processo pelo pool e grava a tarefa numa transação própria.
type Agente struct{ pool *pgxpool.Pool }

// New recebe o pool do main.
func New(pool *pgxpool.Pool) *Agente { return &Agente{pool: pool} }

// ProcessoParado (item 13): "Verificar andamento" para o processo, uma por processo enquanto aberta. O processo não
// tem advogado próprio no NM 2.0, então a tarefa nasce sem responsável e aparece para o admin (cenário 18).
func (a *Agente) ProcessoParado(ctx context.Context, r eventos.Recebido) error {
	proc, err := processo.VerProcesso(ctx, a.pool, r.TenantID, r.Dados.ID("processoId"))
	if errors.Is(err, processo.ErrNaoEncontrada) {
		return nil
	}
	if err != nil {
		return err
	}
	prefixo := "parado:" + proc.ID.String() + ":"
	return pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
		aberta, err := tarefa.AbertaDoAgente(ctx, tx, r.TenantID, prefixo)
		if err != nil || aberta {
			return err
		}
		id, criada, err := tarefa.CriarPeloAgente(ctx, tx, r.TenantID, tarefa.Pedido{
			Origem: tarefa.OrigemAgenteProcessos, ChaveOrigem: prefixo + r.ID.String(), Prioridade: "media",
			Descricao: fmt.Sprintf("Verificar andamento do processo %s — parado há %d dias", processo.FormatarCNJ(proc.NumeroCNJ), proc.DiasParado),
			Motivo:    fmt.Sprintf("O processo está sem movimentação há %d dias", proc.DiasParado),
			Vinculos:  tarefa.Vinculos{ProcessoID: proc.ID},
		})
		if err != nil {
			return err
		}
		registrar(ctx, r, id.String(), criada)
		return nil
	})
}

// PrazoVencendo (item 14): prazo sem tarefa ganha a tarefa do prazo; com tarefa pendente, a prioridade sobe (alta
// 3 dias úteis antes, urgente no dia). Em andamento ou concluída fica como está; prazo cumprido não faz nada.
func (a *Agente) PrazoVencendo(ctx context.Context, r eventos.Recebido) error {
	prioridade, ok := prioridadeDoAviso[r.Dados["tipo"]]
	if !ok {
		return nil
	}
	pz, err := processo.PrazoParaTarefa(ctx, a.pool, r.TenantID, r.Dados.ID("prazoId"))
	if errors.Is(err, processo.ErrNaoEncontrada) || (err == nil && pz.Cumprido) {
		return nil
	}
	if err != nil {
		return err
	}
	motivo := fmt.Sprintf("O prazo do processo %s vence em %s", pz.NumeroCNJ, pz.DataLimite.Format("02/01/2006"))
	return pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
		id, criada, err := tarefa.CriarPeloAgente(ctx, tx, r.TenantID, tarefa.PedidoDoPrazo(pz, tarefa.OrigemAgenteProcessos, motivo, prioridade))
		if err != nil {
			return err
		}
		if !criada {
			if _, err := tarefa.SubirPrioridade(ctx, tx, r.TenantID, id, prioridade); err != nil {
				return err
			}
		}
		registrar(ctx, r, id.String(), criada)
		return nil
	})
}

func registrar(ctx context.Context, r eventos.Recebido, tarefaID string, criada bool) {
	slog.InfoContext(ctx, "agente_processos.decidiu", "tenant_id", r.TenantID.String(), "evento_id", r.ID.String(),
		"evento", string(r.Nome), "tarefa_id", tarefaID, "criada", criada)
}
