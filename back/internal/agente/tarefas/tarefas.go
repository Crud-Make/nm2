// Package tarefas é o agente de Tarefas (spec 045-B): cria tarefa sozinho por regra escrita, a partir dos fatos do
// barramento. Sem IA; cada tarefa leva a origem agente_tarefas, o motivo e a chave do fato.
package tarefas

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/processo"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// Nomes dos assinantes: com o id do evento, a chave de idempotência da entrega (spec 043, cenário 11).
const (
	AssinanteAudiencia = "agente_tarefas.audiencia"
	AssinantePrazo     = "agente_tarefas.prazo"
)

// Agente lê os módulos donos pelo pool e grava a tarefa numa transação própria.
type Agente struct{ pool *pgxpool.Pool }

// New recebe o pool do main.
func New(pool *pgxpool.Pool) *Agente { return &Agente{pool: pool} }

// PrazoCriado (item 9): o prazo lançado na movimentação vira a tarefa do prazo, ligada à movimentação. Prazo já
// cumprido ou apagado não cria; erro de banco volta ao River, e o retry não duplica (a chave é o prazo).
func (a *Agente) PrazoCriado(ctx context.Context, r eventos.Recebido) error {
	pz, err := processo.PrazoParaTarefa(ctx, a.pool, r.TenantID, r.Dados.ID("prazoId"))
	if errors.Is(err, processo.ErrNaoEncontrada) || (err == nil && pz.Cumprido) {
		return nil
	}
	if err != nil {
		return err
	}
	motivo := fmt.Sprintf("Prazo lançado na movimentação do processo %s, com data limite %s",
		pz.NumeroCNJ, pz.DataLimite.Format("02/01/2006"))
	return a.criar(ctx, r, tarefa.PedidoDoPrazo(pz, tarefa.OrigemAgenteTarefas, motivo, "alta"))
}

// criar grava o pedido e registra a decisão; repetido devolve criada = false.
func (a *Agente) criar(ctx context.Context, r eventos.Recebido, p tarefa.Pedido) error {
	return pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
		id, criada, err := tarefa.CriarPeloAgente(ctx, tx, r.TenantID, p)
		if err != nil {
			return err
		}
		slog.InfoContext(ctx, "agente_tarefas.decidiu", "tenant_id", r.TenantID.String(), "evento_id", r.ID.String(),
			"evento", string(r.Nome), "tarefa_id", id.String(), "criada", criada)
		return nil
	})
}

// diasUteisAntes volta n dias úteis a partir do dia (sem contar o próprio dia).
func diasUteisAntes(dia time.Time, n int) time.Time {
	for n > 0 {
		dia = dia.AddDate(0, 0, -1)
		if processo.DiaUtil(dia) {
			n--
		}
	}
	return dia
}

func uuidDe(s string) pgtype.UUID {
	var id pgtype.UUID
	if id.Scan(s) != nil {
		return pgtype.UUID{}
	}
	return id
}
