package conhecimento

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

// Tentativas e prazos do job (spec 022, cenários 6, 9 e 10).
const (
	tentativasIndexar = 8
	esperaSemChave    = time.Hour
	prazoIndexar      = 10 * time.Minute
	prazoGravarFalha  = 5 * time.Second
)

// IndexarArgs é o job de indexação, único por fonte enquanto está na fila.
type IndexarArgs struct {
	TenantID string `json:"tenant_id" river:"unique"`
	FonteID  string `json:"fonte_id" river:"unique"`
}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (IndexarArgs) Kind() string { return "conhecimento.indexar" }

// FilaIndexar é a fila da indexação: uma pasta inteira do Drive entrando não toma as vagas que atendem o WhatsApp.
const FilaIndexar = "indexacao"

// InsertOpts deixa um job por fonte na fila; o já concluído não barra a edição seguinte.
func (IndexarArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: FilaIndexar, MaxAttempts: tentativasIndexar, UniqueOpts: river.UniqueOpts{ByArgs: true, ByState: unicoNaFila}}
}

var unicoNaFila = []rivertype.JobState{rivertype.JobStateAvailable, rivertype.JobStatePending,
	rivertype.JobStateRunning, rivertype.JobStateRetryable, rivertype.JobStateScheduled}

// Indexador é o worker do job conhecimento.indexar.
type Indexador struct {
	river.WorkerDefaults[IndexarArgs]
	servico *Servico
}

// NewIndexador liga o worker ao serviço.
func NewIndexador(s *Servico) *Indexador { return &Indexador{servico: s} }

// Timeout cobre a extração do PDF (60 s) e os lotes de embedding.
func (*Indexador) Timeout(*river.Job[IndexarArgs]) time.Duration { return prazoIndexar }

// Work indexa; falha temporária volta ao River com backoff e, na última tentativa, a fonte fica falhou.
func (w *Indexador) Work(ctx context.Context, job *river.Job[IndexarArgs]) error {
	var tenant, fonte pgtype.UUID
	if tenant.Scan(job.Args.TenantID) != nil || fonte.Scan(job.Args.FonteID) != nil {
		return river.JobCancel(errors.New("conhecimento.indexar: ids inválidos"))
	}
	err := w.servico.Indexar(ctx, tenant, fonte)
	switch {
	case errors.Is(err, ErrSemChave):
		return river.JobSnooze(esperaSemChave)
	case errors.Is(err, errAtivacaoPerdeu):
		// O único do River conta o job em running, então a edição feita agora não pôs job novo: este relê a fonte.
		return river.JobSnooze(0)
	}
	if err != nil && job.Attempt >= job.MaxAttempts {
		// Prazo próprio: com o do job já vencido, a fonte ficaria "indexando" para sempre.
		ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), prazoGravarFalha)
		defer cancelar()
		return w.servico.marcar(ctx, tenant, fonte, estadoFalhou, "Não deu para indexar agora. Use Reindexar para tentar de novo.")
	}
	return err
}

// enfileirar põe o job na transação de quem gravou a fonte: dado e job nascem juntos.
func (s *Servico) enfileirar(ctx context.Context, tx pgx.Tx, tenant, fonte pgtype.UUID) error {
	if _, err := s.fila.InsertTx(ctx, tx, IndexarArgs{TenantID: tenant.String(), FonteID: fonte.String()}, nil); err != nil {
		return fmt.Errorf("enfileirar indexação: %w", err)
	}
	return nil
}
