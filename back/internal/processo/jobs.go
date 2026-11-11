package processo

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
)

// LerEmailsArgs é o job periódico que lê as caixas conectadas.
type LerEmailsArgs struct{}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (LerEmailsArgs) Kind() string { return "processo.ler_emails" }

// LeitorEmails é o worker do job processo.ler_emails.
type LeitorEmails struct {
	river.WorkerDefaults[LerEmailsArgs]
	modulo *Modulo
}

// NewLeitorEmails liga o worker ao módulo.
func NewLeitorEmails(m *Modulo) *LeitorEmails {
	return &LeitorEmails{modulo: m}
}

// Work atende a interface do River; o trabalho fica em LerEmails, testável sem a fila.
func (w *LeitorEmails) Work(ctx context.Context, _ *river.Job[LerEmailsArgs]) error {
	return w.modulo.LerEmails(ctx)
}

// LeituraPeriodica roda a cada minuto; único por minuto para não empilhar rodadas.
func LeituraPeriodica() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(time.Minute), func() (river.JobArgs, *river.InsertOpts) {
		return LerEmailsArgs{}, &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByPeriod: time.Minute}}
	}, &river.PeriodicJobOpts{RunOnStart: true})
}

// tentativasLer: o Leitor chama a IA; 5 tentativas com a espera crescente do River.
const tentativasLer = 5

// LerMovimentacaoArgs é o job movimentacao.ler (spec 026, cenário 24): nasce na transação que grava a movimentação,
// do e-mail ou da equipe. O worker é o agente Leitor de movimentações.
type LerMovimentacaoArgs struct {
	TenantID       string `json:"tenant_id"`
	MovimentacaoID string `json:"movimentacao_id"`
}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (LerMovimentacaoArgs) Kind() string { return "movimentacao.ler" }

// InsertOpts põe uma leitura só na fila por movimentação.
func (LerMovimentacaoArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: tentativasLer, UniqueOpts: river.UniqueOpts{ByArgs: true}}
}

// enfileirarLeitura põe o Leitor na fila dentro da transação da movimentação: as duas nascem juntas ou nenhuma.
func enfileirarLeitura(ctx context.Context, tx pgx.Tx, fila *river.Client[pgx.Tx], tenantID, movimentacaoID pgtype.UUID) error {
	args := LerMovimentacaoArgs{TenantID: tenantID.String(), MovimentacaoID: movimentacaoID.String()}
	if _, err := fila.InsertTx(ctx, tx, args, nil); err != nil {
		return fmt.Errorf("enfileirar %s: %w", args.Kind(), err)
	}
	return nil
}
