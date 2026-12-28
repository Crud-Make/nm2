package agente

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/conversa"
)

// O retorno sai das 8 h às 20 h de São Paulo, todo dia, como as automações (cenário 6).
const (
	retornoAbreAs  = 8
	retornoFechaAs = 20
)

// RetornoArgs é o job agente.retorno, agendado para a hora do retorno; ParaQuando separa o job de uma data antiga.
type RetornoArgs struct {
	TenantID   string    `json:"tenant_id"`
	ConversaID string    `json:"conversa_id"`
	RetornoID  string    `json:"retorno_id"`
	ParaQuando time.Time `json:"para_quando"`
}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (RetornoArgs) Kind() string { return "agente.retorno" }

// InsertOpts dá as mesmas 5 tentativas do turno (cenário 8).
func (RetornoArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: tentativas} }

// Retornador é o worker do disparo do retorno (spec 028, cenários 5 a 8).
type Retornador struct {
	river.WorkerDefaults[RetornoArgs]
	t        *Turno
	template TemplateDoAviso // o template de retorno do escritório, para fora da janela
}

// NewRetornador usa o mesmo turno do Atendimento; template acha o template aprovado de retorno (spec 009).
func NewRetornador(t *Turno, template TemplateDoAviso) *Retornador {
	return &Retornador{t: t, template: template}
}

// Timeout é o do turno: o disparo roda um turno inteiro.
func (*Retornador) Timeout(*river.Job[RetornoArgs]) time.Duration { return tetoDoTurno }

// Work atende a interface do River; o trabalho fica em trabalhar, testável sem o worker rodando.
func (r *Retornador) Work(ctx context.Context, job *river.Job[RetornoArgs]) error {
	return r.trabalhar(ctx, river.ClientFromContext[pgx.Tx](ctx), job)
}

// trabalhar: cancelado ou remarcado, o job morre quieto; fora do horário, espera sem gastar tentativa (cenário 6).
// Já disparado é a nova tentativa de quem falhou: segue sem marcar de novo.
func (r *Retornador) trabalhar(ctx context.Context, fila *river.Client[pgx.Tx], job *river.Job[RetornoArgs]) error {
	var tenant, id pgtype.UUID
	if err := errors.Join(tenant.Scan(job.Args.TenantID), id.Scan(job.Args.RetornoID)); err != nil {
		return river.JobCancel(fmt.Errorf("ids do retorno inválidos: %w", err))
	}
	ret, err := db.New(r.t.Pool).VerRetorno(ctx, db.VerRetornoParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return river.JobCancel(fmt.Errorf("retorno não existe: %w", err))
	}
	if err != nil {
		return fmt.Errorf("ler retorno: %w", err)
	}
	if ret.CanceladoEm.Valid || !ret.ParaQuando.Time.Equal(job.Args.ParaQuando) {
		return nil
	}
	if !ret.DisparadoEm.Valid {
		if espera := esperaDaAbertura(r.t.agora()); espera > 0 {
			return river.JobSnooze(espera)
		}
	}
	c, err := conversa.ContextoDoAgente(ctx, r.t.Pool, tenant, ret.ConversaID)
	if errors.Is(err, conversa.ErrNaoEncontrada) {
		return river.JobCancel(err)
	}
	if err != nil {
		return fmt.Errorf("contexto do retorno: %w", err)
	}
	return r.disparar(ctx, fila, tentativa{job.Attempt, job.MaxAttempts}, ret, c)
}

// disparar confere se o retorno ainda cabe (cenário 10) e manda: dentro da janela, o turno do agente; fora, o template
// de retorno (cenário 7). A marcação vem antes do envio: o cancelamento perde a corrida.
func (r *Retornador) disparar(ctx context.Context, fila *river.Client[pgx.Tx], tent tentativa, ret db.Retorno, c conversa.Contexto) error {
	if !ret.DisparadoEm.Valid {
		m, cancela, err := r.motivoParaCancelar(ctx, ret.TenantID, ret.ConversaID, c)
		if err != nil || cancela {
			return errors.Join(err, cancelarPeloSistema(ctx, r.t.Pool, ret.TenantID, ret.ConversaID, m))
		}
	}
	if !c.JanelaAberta {
		return r.foraDaJanela(ctx, tent, ret, c)
	}
	ret, segue, err := r.marcar(ctx, ret)
	if err != nil || !segue {
		return err
	}
	return r.t.rodarRetorno(ctx, fila, tent, ret.TenantID, retornoDe(ret))
}

// marcar grava o disparo; já disparado (nova tentativa) segue como está. segue=false: cancelado no meio do caminho.
func (r *Retornador) marcar(ctx context.Context, ret db.Retorno) (db.Retorno, bool, error) {
	if ret.DisparadoEm.Valid {
		return ret, true, nil
	}
	marcado, err := db.New(r.t.Pool).MarcarRetornoDisparado(ctx, db.MarcarRetornoDisparadoParams{TenantID: ret.TenantID, ID: ret.ID})
	if errors.Is(err, pgx.ErrNoRows) {
		return ret, false, nil
	}
	if err != nil {
		return ret, false, fmt.Errorf("marcar retorno disparado: %w", err)
	}
	return marcado, true, nil
}

// motivoParaCancelar: a conversa com a equipe (na caixa ou no celular), o contato que pediu para parar, o canal fora ou o
// agente desligado.
func (r *Retornador) motivoParaCancelar(ctx context.Context, tenant, conv pgtype.UUID, c conversa.Contexto) (motivo, bool, error) {
	switch {
	case c.Bloqueado:
		return canceladoOptOut, true, nil
	case c.Atendimento != atendimentoIA:
		return canceladoForaDaIA, true, nil
	case c.CanalCaiu:
		return canceladoCanal, true, nil
	case c.CelularEmUso:
		return fimCelular, true, nil
	}
	if _, perdido, err := perdaDa(ctx, r.t.Pool, tenant, conv); err != nil || perdido {
		return canceladoPerdido, perdido, err
	}
	ligado, err := db.New(r.t.Pool).AtendimentoLigado(ctx, tenant)
	if err != nil {
		return motivo{}, false, fmt.Errorf("atendimento ligado: %w", err)
	}
	return canceladoDesligado, !ligado, nil
}

// esperaDaAbertura é quanto falta para as 8 h; 0 dentro do horário.
func esperaDaAbertura(agora time.Time) time.Duration {
	l := agora.In(fusoDoMes)
	if l.Hour() >= retornoAbreAs && l.Hour() < retornoFechaAs {
		return 0
	}
	abre := time.Date(l.Year(), l.Month(), l.Day(), retornoAbreAs, 0, 0, 0, fusoDoMes)
	if !l.Before(abre) {
		abre = abre.AddDate(0, 0, 1)
	}
	return abre.Sub(agora)
}

// logDisparado é o retorno.disparado.v1: saiu diz se a mensagem chegou a sair; motivo é o código de quando não saiu.
func logDisparado(ctx context.Context, tenant, conv, retorno pgtype.UUID, saiu bool, motivo string) {
	slog.InfoContext(ctx, EventoRetornoDisparado, "tenant_id", tenant.String(), "conversa_id", conv.String(),
		"retorno_id", retorno.String(), "saiu", saiu, "motivo", motivo)
}
