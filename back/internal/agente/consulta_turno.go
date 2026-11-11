package agente

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/conversa"
)

// RespondidaArgs é o job do turno da resposta (cenário 7); EventoID separa as respostas de uma mesma consulta.
type RespondidaArgs struct {
	TenantID   string `json:"tenant_id"`
	ConversaID string `json:"conversa_id"`
	EventoID   string `json:"evento_id"`
}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (RespondidaArgs) Kind() string { return "agente.consulta_respondida" }

// InsertOpts dá as mesmas 5 tentativas do turno.
func (RespondidaArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: tentativas} }

// Respondedor é o worker do turno da resposta da equipe (spec 021, cenário 7).
type Respondedor struct {
	river.WorkerDefaults[RespondidaArgs]
	t *Turno
}

// NewRespondedor usa o mesmo turno do Atendimento.
func NewRespondedor(t *Turno) *Respondedor { return &Respondedor{t: t} }

// Timeout é o do turno: a resposta roda um turno inteiro.
func (*Respondedor) Timeout(*river.Job[RespondidaArgs]) time.Duration { return tetoDoTurno }

// Work atende a interface do River; o trabalho fica em trabalhar, testável sem o worker rodando.
func (r *Respondedor) Work(ctx context.Context, job *river.Job[RespondidaArgs]) error {
	return r.trabalhar(ctx, river.ClientFromContext[pgx.Tx](ctx), job)
}

func (r *Respondedor) trabalhar(ctx context.Context, fila *river.Client[pgx.Tx], job *river.Job[RespondidaArgs]) error {
	var tenant, conv, evento pgtype.UUID
	if err := errors.Join(tenant.Scan(job.Args.TenantID), conv.Scan(job.Args.ConversaID), evento.Scan(job.Args.EventoID)); err != nil {
		return river.JobCancel(fmt.Errorf("ids da resposta inválidos: %w", err))
	}
	t := r.t
	return t.comTrava(ctx, tenant, conv, func() error {
		e, err := t.abrirResposta(ctx, tenant, conv, evento)
		if err != nil || e == nil {
			return err
		}
		e.fila = fila
		if _, err := t.concluir(ctx, fila, tentativa{job.Attempt, job.MaxAttempts}, e); err != nil {
			return err
		}
		return t.depoisDaResposta(ctx, e)
	})
}

// abrirResposta abre o turno da resposta; nil sem erro quando não há turno (já fechado, ou agente desligado, com aviso).
func (t *Turno) abrirResposta(ctx context.Context, tenant, conv, evento pgtype.UUID) (*execucao, error) {
	q := db.New(t.Pool)
	ev, err := q.VerEventoConsulta(ctx, db.VerEventoConsultaParams{TenantID: tenant, ID: evento})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && ev.Tipo != EventoRespondida) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ler resposta da equipe: %w", err)
	}
	c, err := conversa.ContextoDoAgente(ctx, t.Pool, tenant, conv)
	if errors.Is(err, conversa.ErrNaoEncontrada) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("contexto da resposta: %w", err)
	}
	papel, err := q.LerPapelParaTurno(ctx, db.LerPapelParaTurnoParams{TenantID: tenant, Papel: PapelAtendimento})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !papel.Ligado) {
		return nil, t.avisarRespostaParada(ctx, tenant, conv, "O atendimento automático está desligado; fale com o cliente.")
	}
	if err != nil {
		return nil, fmt.Errorf("ler papel da resposta: %w", err)
	}
	papel, agente, err := t.papelDoDisparo(ctx, tenant, c, papel)
	if err != nil {
		return nil, err
	}
	turno, err := q.AbrirTurnoDaConsulta(ctx, db.AbrirTurnoDaConsultaParams{
		TenantID: tenant, ConversaID: conv, EventoConsultaID: evento, VersaoID: papel.VersaoID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("abrir turno da resposta: %w", err)
	}
	e := &execucao{tenant: tenant, conv: conv, turno: turno, c: c, papel: papel, agente: agente, inicio: t.agora(), contaVeto: map[string]int{},
		resposta: &RespostaDaEquipe{Acao: ev.Acao.String, Titulo: ev.Titulo, Falta: ev.Falta, Texto: ev.Texto.String}}
	return e, t.prepararResposta(ctx, e)
}

// prepararResposta: como no disparo do retorno, só canal, atendimento e bloqueio param o turno.
func (t *Turno) prepararResposta(ctx context.Context, e *execucao) error {
	e.rajada, e.audio = rajada(e.c.Mensagens)
	if m, para := filtroDoDisparo(e.c); para {
		e.encerrar(resultadoFiltrado, m)
		return nil
	}
	var err error
	if e.saidas, err = conversa.UltimasSaidas(ctx, t.Pool, e.tenant, e.conv); err != nil {
		return fmt.Errorf("últimas saídas: %w", err)
	}
	if e.consulta, err = VerConsultaAberta(ctx, t.Pool, e.tenant, e.conv); err != nil {
		return err
	}
	return t.lerRetorno(ctx, e)
}

// depoisDaResposta avisa a equipe da resposta que não chegou ao cliente; quem escreveu no meio já tem o turno dele.
func (t *Turno) depoisDaResposta(ctx context.Context, e *execucao) error {
	if e.enviadas > 0 || e.motivo == fimClienteEscreveu {
		return nil
	}
	return t.avisarRespostaParada(ctx, e.tenant, e.conv, "O atendimento automático não levou a resposta da equipe; fale com o cliente.")
}

// avisarRespostaParada abre o aviso na Central para a equipe não achar que o cliente já sabe da resposta.
func (t *Turno) avisarRespostaParada(ctx context.Context, tenant, conv pgtype.UUID, corpo string) error {
	err := aviso.Abrir(ctx, t.Pool, aviso.Novo{
		TenantID: tenant, Tipo: aviso.AgenteFalhou, Gravidade: aviso.Atencao, RefTipo: "conversa", RefID: conv,
		Titulo: tituloRespostaParada, Corpo: corpo,
	})
	if err != nil {
		return fmt.Errorf("aviso da resposta que não saiu: %w", err)
	}
	return nil
}

// tituloRespostaParada é o título do aviso da resposta da equipe que não chegou ao cliente (cenário 7).
const tituloRespostaParada = "Resposta da consulta não saiu"

// blocoDaResposta vai no contexto volátil do turno da resposta: a decisão da equipe, que o agente nunca reinterpreta.
func blocoDaResposta(e *execucao) string {
	r := e.resposta
	if r == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "\n## Resposta da equipe\nVocê consultou a equipe sobre %q e perguntou: %s\n", r.Titulo, r.Falta)
	switch r.Acao {
	case AcaoPrecisoDoCliente:
		fmt.Fprintf(&b, "A equipe precisa de uma informação do cliente: %s\n"+
			"Pergunte ao cliente, com suas palavras. Quando ele responder, use atualizar_consulta.\n", r.Texto)
	default:
		fmt.Fprintf(&b, "A equipe decidiu: %s\n"+
			"Leve a resposta ao cliente com suas palavras, sem mudar a decisão, e encerre o assunto.\n", r.Texto)
	}
	return b.String()
}
