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
	"github.com/Crud-Make/nm2/api/internal/captacao"
	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/ligacao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/recrutamento"
)

// Freios do turno (spec 018, cenários 2, 6, 8, 10, 12 e 20); padrão no servidor, sem tela.
const (
	agrupar           = 8 * time.Second
	maxPassos         = 10
	maxEnvios         = 3
	tetoRespostaVelha = 120 * time.Second
	tentativas        = 5
	limiteDoMesmoVeto = 3
	maxTokensResposta = 1024
	tetoDoTurno       = 15 * time.Minute
	esperaTrava       = 5 * time.Second
	prazoGravar       = 5 * time.Second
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
	// Recrutamento atende as ferramentas de candidato (spec 048); nil recusa.
	Recrutamento *recrutamento.Servico
	// Ligacoes atende a leitura do parecer de ligação (spec 050); nil recusa.
	Ligacoes *ligacao.Servico
	Captacao *captacao.Modulo // links de campanha (spec 047-B1)
	Nicho    Nicho            // as palavras do nicho entram no detector junto com as do escritório (cenário 32)
	// TetoPadraoDolares é o teto mensal da IA de quem não tem teto próprio; 0 = sem limite (spec 023).
	TetoPadraoDolares float64
	// Conhecimento é opcional: nil, a consulta à base nunca entra no turno.
	Conhecimento Conhecimento
	// ChaveCPF confere o CPF na consulta do processo (spec 026); a zero desliga e a consulta passa à equipe.
	ChaveCPF contato.ChaveCPF
}

// Turno é o worker do job agente.turno: o agente de Atendimento responde a conversa.
type Turno struct {
	river.WorkerDefaults[TurnoArgs]
	Dependencias
	vetos   *Vetos
	consumo consumo
	agora   func() time.Time
}

// NewTurno monta o worker; os vetos usam o mesmo modelo.
func NewTurno(d Dependencias) *Turno {
	return &Turno{Dependencias: d, vetos: NewVetos(d.Modelo), consumo: novoConsumo(d.Pool, d.TetoPadraoDolares), agora: time.Now}
}

// Timeout é o prazo da trava da conversa: o job nunca roda além dele.
func (*Turno) Timeout(*river.Job[TurnoArgs]) time.Duration { return tetoDoTurno }

// Work atende a interface do River; o trabalho fica em trabalhar, testável sem o worker rodando.
func (t *Turno) Work(ctx context.Context, job *river.Job[TurnoArgs]) error {
	return t.trabalhar(ctx, river.ClientFromContext[pgx.Tx](ctx), job)
}

// trabalhar trava a conversa e roda o turno; trava ocupada espera e tenta de novo (cenário 4).
func (t *Turno) trabalhar(ctx context.Context, fila *river.Client[pgx.Tx], job *river.Job[TurnoArgs]) error {
	var tenant, conv pgtype.UUID
	if err := errors.Join(tenant.Scan(job.Args.TenantID), conv.Scan(job.Args.ConversaID)); err != nil {
		return river.JobCancel(fmt.Errorf("ids do turno inválidos: %w", err))
	}
	return t.comTrava(ctx, tenant, conv, func() error {
		return t.rodar(ctx, fila, tentativa{job.Attempt, job.MaxAttempts}, tenant, conv)
	})
}

// comTrava roda f com a conversa travada; ocupada, o job dorme e tenta de novo.
func (t *Turno) comTrava(ctx context.Context, tenant, conv pgtype.UUID, f func() error) error {
	// A trava é uma linha com prazo, não uma conexão segura: o pool é pequeno e a IA demora (prazo cobre queda).
	q := db.New(t.Pool)
	// O Postgres guarda microssegundos; o prazo vai truncado para o destravar achar a mesma linha.
	ate := pgtype.Timestamptz{Time: t.agora().Add(tetoDoTurno).Truncate(time.Microsecond), Valid: true}
	travou, err := q.TravarConversa(ctx, db.TravarConversaParams{TenantID: tenant, ConversaID: conv, Ate: ate})
	if err != nil {
		return fmt.Errorf("travar conversa: %w", err)
	}
	if !travou {
		return river.JobSnooze(esperaTrava)
	}
	defer t.destravar(ctx, tenant, conv, ate)
	return f()
}

// destravar solta só a própria trava, pelo prazo gravado; a de outro turno fica.
func (t *Turno) destravar(ctx context.Context, tenant, conv pgtype.UUID, ate pgtype.Timestamptz) {
	ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), prazoGravar)
	defer cancelar()
	if err := db.New(t.Pool).DestravarConversa(ctx, db.DestravarConversaParams{TenantID: tenant, ConversaID: conv, Ate: ate}); err != nil {
		slog.ErrorContext(ctx, "agente: destravar conversa falhou; a trava vence no prazo", "erro", err)
	}
}

// tentativa é a do job no River: a última falha passa ao humano.
type tentativa struct{ atual, maximo int }

// rodar abre o turno da última entrada e conduz; o cliente que escreveu de novo antes do 1º envio recomeça o turno.
func (t *Turno) rodar(ctx context.Context, fila *river.Client[pgx.Tx], tent tentativa, tenant, conv pgtype.UUID) error {
	inicio := t.agora()
	for {
		e, err := t.abrir(ctx, tenant, conv, inicio)
		if err != nil || e == nil {
			return err
		}
		e.fila = fila
		recomecar, err := t.concluir(ctx, fila, tent, e)
		if err != nil || !recomecar {
			return err
		}
	}
}

// concluir conduz o turno aberto, grava o uso e fecha; recomecar quando o cliente escreveu antes do 1º envio (cenário 6).
func (t *Turno) concluir(ctx context.Context, fila *river.Client[pgx.Tx], tent tentativa, e *execucao) (bool, error) {
	err := t.conduzir(ctx, e)
	// Toda tentativa grava o que gastou, inclusive a que falhou (cenário 25).
	if errUso := t.gravarUso(ctx, e); errUso != nil {
		return false, errors.Join(err, errUso)
	}
	if errors.Is(err, errRecomecar) {
		e.encerrar(resultadoFiltrado, fimClienteEscreveu)
		return true, t.fechar(ctx, fila, e)
	}
	if err != nil {
		return false, t.depoisDaFalha(ctx, fila, tent, e, err)
	}
	return false, t.fechar(ctx, fila, e)
}

// depoisDaFalha: chave recusada não repete; a 5ª falha passa ao humano; antes disso o River repete.
func (t *Turno) depoisDaFalha(ctx context.Context, fila *river.Client[pgx.Tx], tent tentativa, e *execucao, err error) error {
	slog.WarnContext(ctx, "agente: turno falhou", "tentativa", tent.atual, "erro", err)
	switch {
	case errors.Is(err, ia.ErrChaveRecusada):
		return river.JobCancel(errors.Join(err, t.falhar(ctx, fila, e, fimChaveRecusou)))
	case tent.atual >= tent.maximo:
		return errors.Join(err, t.falhar(ctx, fila, e, fimFalhou))
	}
	return err
}
