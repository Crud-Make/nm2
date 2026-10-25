package agente

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agenda"
	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Freios do turno (spec 018, cenários 2, 6, 8, 10, 12 e 20); padrão no servidor, sem tela.
const (
	agrupar            = 8 * time.Second
	maxPassos          = 10
	maxEnvios          = 3
	tetoRespostaVelha  = 120 * time.Second
	tentativas         = 5
	limiteDoMesmoVeto  = 3
	maxTokensResposta  = 1024
	tetoDoTurno        = 15 * time.Minute
	esperaTrava        = 5 * time.Second
	prazoDestravar     = 5 * time.Second
	motivoChaveRecusou = "A chave da IA foi recusada"
	motivoFalhou       = "O atendimento automático falhou"
)

// TurnoArgs é o job agente.turno: uma conversa a responder; a mensagem gatilho é a última entrada quando roda.
type TurnoArgs struct {
	TenantID   string `json:"tenant_id"`
	ConversaID string `json:"conversa_id"`
}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (TurnoArgs) Kind() string { return "agente.turno" }

// InsertOpts dá as 5 tentativas com espera crescente do River (cenário 12).
func (TurnoArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: tentativas} }

// Dependencias é o que o turno usa; o main liga os módulos donos.
type Dependencias struct {
	Pool      *pgxpool.Pool
	Modelo    ia.Modelo
	Conversas *conversa.Modulo
	Agenda    *agenda.Modulo
}

// Turno é o worker do job agente.turno: o agente de Atendimento responde a conversa.
type Turno struct {
	river.WorkerDefaults[TurnoArgs]
	Dependencias
	vetos *Vetos
	agora func() time.Time
}

// NewTurno monta o worker; os vetos usam o mesmo modelo.
func NewTurno(d Dependencias) *Turno {
	return &Turno{Dependencias: d, vetos: NewVetos(d.Modelo), agora: time.Now}
}

// Timeout cobre 10 passos de até 120 s cada com folga; a conexão da trava nunca passa disso.
func (*Turno) Timeout(*river.Job[TurnoArgs]) time.Duration { return tetoDoTurno }

// Work atende a interface do River; o trabalho fica em trabalhar, testável sem o worker rodando.
func (t *Turno) Work(ctx context.Context, job *river.Job[TurnoArgs]) error {
	return t.trabalhar(ctx, river.ClientFromContext[pgx.Tx](ctx), job)
}

// trabalhar trava a conversa numa conexão dedicada (trava de sessão: nada de transação aberta durante a IA).
func (t *Turno) trabalhar(ctx context.Context, fila *river.Client[pgx.Tx], job *river.Job[TurnoArgs]) error {
	var tenant, conv pgtype.UUID
	if err := errors.Join(tenant.Scan(job.Args.TenantID), conv.Scan(job.Args.ConversaID)); err != nil {
		return river.JobCancel(fmt.Errorf("ids do turno inválidos: %w", err))
	}
	conn, err := t.Pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("conexão da trava do turno: %w", err)
	}
	defer conn.Release()
	travou, err := db.New(conn).TravarConversa(ctx, conv)
	if err != nil {
		return fmt.Errorf("travar conversa: %w", err)
	}
	if !travou {
		return river.JobSnooze(esperaTrava)
	}
	defer destravar(ctx, conn, conv)
	return t.rodar(ctx, fila, job, tenant, conv)
}

// destravar solta a trava na mesma conexão; se falhar, fecha a conexão, e o Postgres solta a trava com ela.
func destravar(ctx context.Context, conn *pgxpool.Conn, conv pgtype.UUID) {
	ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), prazoDestravar)
	defer cancelar()
	err := db.New(conn).DestravarConversa(ctx, conv)
	if err == nil {
		return
	}
	slog.ErrorContext(ctx, "agente: destravar conversa falhou; fechando a conexão", "erro", err)
	if err := conn.Conn().Close(ctx); err != nil {
		slog.ErrorContext(ctx, "agente: fechar conexão da trava", "erro", err)
	}
}

// rodar abre o turno da última entrada e conduz; o cliente que escreveu de novo antes do 1º envio recomeça o turno.
func (t *Turno) rodar(ctx context.Context, fila *river.Client[pgx.Tx], job *river.Job[TurnoArgs], tenant, conv pgtype.UUID) error {
	inicio := t.agora()
	for {
		e, err := t.abrir(ctx, tenant, conv, inicio)
		if err != nil || e == nil {
			return err
		}
		err = t.conduzir(ctx, e)
		if errors.Is(err, errRecomecar) {
			e.encerrar(resultadoFiltrado, "O cliente escreveu de novo antes da resposta")
			if err := t.fechar(ctx, fila, e); err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return t.depoisDaFalha(ctx, fila, job, e, err)
		}
		return t.fechar(ctx, fila, e)
	}
}

// depoisDaFalha: chave recusada não repete; a 5ª falha passa ao humano; antes disso o River repete.
func (t *Turno) depoisDaFalha(ctx context.Context, fila *river.Client[pgx.Tx], job *river.Job[TurnoArgs], e *execucao, err error) error {
	slog.WarnContext(ctx, "agente: turno falhou", "tentativa", job.Attempt, "erro", err)
	switch {
	case errors.Is(err, ia.ErrChaveRecusada):
		return river.JobCancel(errors.Join(err, t.falhar(ctx, fila, e, motivoChaveRecusou)))
	case job.Attempt >= job.MaxAttempts:
		return errors.Join(err, t.falhar(ctx, fila, e, motivoFalhou))
	}
	return err
}
