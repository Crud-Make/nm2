package equipe

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// FilaDemorada é a fila do que a pessoa pede ao Caco e passa do tempo da conversa; as vagas são próprias para não
// tomar as que atendem o WhatsApp.
const FilaDemorada = "demorada"

// prazoAviso é o do aviso na conversa e do fim do job, à parte do prazo do trabalho.
const prazoAviso = 10 * time.Second

// opcoesDemorada: um job por vez para os argumentos marcados como únicos; o terminado não barra o próximo pedido.
// As tentativas são da falha do banco: a parada do processo não gasta nenhuma.
var opcoesDemorada = &river.InsertOpts{Queue: FilaDemorada, MaxAttempts: 3, UniqueOpts: river.UniqueOpts{ByArgs: true,
	ByState: []rivertype.JobState{rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRunning,
		rivertype.JobStateRetryable, rivertype.JobStateScheduled}}}

// entrada só insere jobs (sem pool): quem pede é montado antes do cliente que os trabalha.
var entrada = sync.OnceValues(func() (*river.Client[pgx.Tx], error) {
	return river.NewClient(riverpgxv5.New(nil), &river.Config{})
})

// Enfileirar põe o pedido da chamada na fila demorada; true diz que já há um igual esperando ou rodando, e nada entra.
// A conversa repetida pelo River não pede de novo o que já pediu (UmaVez).
func Enfileirar(ctx context.Context, pool *pgxpool.Pool, c ia.Chamada, args river.JobArgs) (bool, error) {
	return UmaVez(ctx, c, func() (bool, error) {
		fila, err := entrada()
		if err != nil {
			return false, fmt.Errorf("cliente da fila: %w", err)
		}
		repetido := false
		err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			r, err := fila.InsertTx(ctx, tx, args, opcoesDemorada)
			if err != nil {
				return fmt.Errorf("enfileirar %s: %w", args.Kind(), err)
			}
			repetido = r.UniqueSkippedAsDuplicate
			return nil
		})
		return repetido, err
	})
}

// Avisar posta uma mensagem do Caco na conversa da pessoa com o agente, na transação dada.
type Avisar func(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, texto string) error

// Demorada roda fazer e leva o texto dele à pessoa, um aviso por pedido. repete é a falha passageira, que volta à fila
// até a última tentativa; com o processo parando, o job volta sempre e a pessoa não ouve falha.
func Demorada[T river.JobArgs](ctx context.Context, pool *pgxpool.Pool, job *river.Job[T], quem sessao.Identidade, avisar Avisar,
	fazer func() (texto string, repete bool, err error)) error {
	texto, err := textoDoJob(ctx, job, fazer)
	if err != nil {
		return err
	}
	// contexto próprio: o aviso sai com o prazo do trabalho vencido e com o processo parando.
	ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), prazoAviso)
	defer cancelar()
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := avisar(ctx, tx, quem, texto); err != nil {
			return err
		}
		// o fim do job entra na transação do aviso: ou ficam os dois, ou a repetição avisa.
		_, err := river.JobCompleteTx[*riverpgxv5.Driver](ctx, tx, job)
		return err
	})
	if err != nil {
		slog.ErrorContext(ctx, job.Kind+": aviso", "tenant_id", quem.TenantID.String(), "erro", err)
		return fmt.Errorf("avisar a pessoa: %w", err)
	}
	return nil
}

// textoDoJob devolve o texto que a tentativa anterior gravou no job, quando só o aviso falhou, ou roda fazer.
func textoDoJob[T river.JobArgs](ctx context.Context, job *river.Job[T], fazer func() (string, bool, error)) (string, error) {
	var texto string
	if json.Unmarshal(job.Output(), &texto) == nil {
		return texto, nil
	}
	texto, repete, err := fazer()
	switch {
	case err != nil && errors.Is(ctx.Err(), context.Canceled):
		return "", fmt.Errorf("interrompido pela parada: %w", errors.Join(ctx.Err(), err))
	case err != nil && repete && job.Attempt < job.MaxAttempts:
		return "", err
	}
	return texto, river.RecordOutput(ctx, texto)
}
