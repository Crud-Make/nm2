package automacao

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/automacao/acao"
	"github.com/Crud-Make/nm2/api/internal/automacao/gatilho"
	"github.com/Crud-Make/nm2/api/internal/automacao/internal/db"
	"github.com/Crud-Make/nm2/api/internal/conversa"
)

// tentativas é o teto do retry de infraestrutura (item 15); a espera cresce a cada tentativa (política do River).
const tentativas = 5

// ExecutarArgs é o job que roda as ações de uma execução; único pelos args, então nunca dois ao mesmo tempo.
type ExecutarArgs struct {
	TenantID   pgtype.UUID `json:"tenantId"`
	ExecucaoID pgtype.UUID `json:"execucaoId"`
}

// Kind identifica o job no River.
func (ExecutarArgs) Kind() string { return "automacao.executar" }

// InsertOpts dá as 5 tentativas e a unicidade por execução.
func (ExecutarArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: tentativas, UniqueOpts: river.UniqueOpts{ByArgs: true}}
}

// Executor é o worker que roda as ações da execução.
type Executor struct {
	river.WorkerDefaults[ExecutarArgs]
	m *Modulo
}

// NewExecutor recebe o módulo do main.
func NewExecutor(m *Modulo) *Executor { return &Executor{m: m} }

// Work espera o horário de envio sem gastar tentativa (snooze); na última tentativa que falha, desiste e avisa.
func (e *Executor) Work(ctx context.Context, job *river.Job[ExecutarArgs]) error {
	espera, err := e.m.executar(ctx, job.Args.TenantID, job.Args.ExecucaoID, time.Now())
	if err != nil && job.Attempt >= job.MaxAttempts {
		return errors.Join(err, e.m.desistir(ctx, job.Args.TenantID, job.Args.ExecucaoID, err))
	}
	if err != nil {
		return err
	}
	if espera > 0 {
		return river.JobSnooze(espera)
	}
	return nil
}

// pendente é a execução ainda por terminar, com a regra e o que já foi feito numa tentativa anterior.
type pendente struct {
	exec   db.ExecucaoRow
	regra  Regra
	feitas []AcaoExecutada
}

// carregar devolve ok false quando não há o que fazer: execução concluída, ou ela e a regra apagadas.
func (m *Modulo) carregar(ctx context.Context, tenantID, id pgtype.UUID) (pendente, bool, error) {
	q := db.New(m.pool)
	e, err := q.Execucao(ctx, db.ExecucaoParams{TenantID: tenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return pendente{}, false, nil
	}
	if err != nil {
		return pendente{}, false, fmt.Errorf("ler execução: %w", err)
	}
	if e.Resultado != resultadoEmAndamento && e.Resultado != resultadoAguardando {
		return pendente{}, false, nil
	}
	r, err := ver(ctx, q, tenantID, e.RegraID)
	if errors.Is(err, ErrNaoEncontrada) {
		return pendente{}, false, nil
	}
	if err != nil {
		return pendente{}, false, err
	}
	p := pendente{exec: e, regra: r}
	if err := json.Unmarshal(e.Acoes, &p.feitas); err != nil {
		return pendente{}, false, fmt.Errorf("ler ações da execução: %w", err)
	}
	// As que esperavam o horário ainda não rodaram; as feitas antes da espera não rodam de novo (item 12).
	p.feitas = slices.DeleteFunc(p.feitas, func(a AcaoExecutada) bool { return a.Status == statusAguardando })
	return p, true, nil
}

// executar roda as ações que faltam, em ordem; uma que pula ou falha não para as seguintes (item 14). Devolve quanto
// esperar quando a execução fica aguardando o horário (item 10). error é infraestrutura: o River tenta de novo.
func (m *Modulo) executar(ctx context.Context, tenantID, id pgtype.UUID, agora time.Time) (time.Duration, error) {
	p, ok, err := m.carregar(ctx, tenantID, id)
	if err != nil || !ok {
		return 0, err
	}
	if p.exec.Resultado == resultadoAguardando && p.exec.AguardarAte.Time.After(agora) {
		return p.exec.AguardarAte.Time.Sub(agora), nil
	}
	if !p.regra.Ativa {
		return 0, m.salvar(ctx, tenantID, id, completar(p.feitas, p.regra.Acoes, acao.Pulada, motivoRegraPausada), time.Time{})
	}
	passou, err := m.ancoraPassou(ctx, tenantID, p.exec)
	if err != nil {
		return 0, err
	}
	if passou {
		return 0, m.salvar(ctx, tenantID, id, completar(p.feitas, p.regra.Acoes, acao.Pulada, motivoConversaAndou), time.Time{})
	}
	if slices.ContainsFunc(p.regra.Acoes[len(p.feitas):], acao.MandaMensagem) && !m.dentroDoHorario(agora) {
		ate := m.proximaAbertura(agora)
		return ate.Sub(agora), m.salvar(ctx, tenantID, id, completar(p.feitas, p.regra.Acoes, statusAguardando, ""), ate)
	}
	c, ok, err := m.contextoDe(ctx, tenantID, id, p)
	if err != nil || !ok {
		return 0, err
	}
	return 0, m.rodar(ctx, c, p)
}

// contextoDe monta de onde as ações vêm; ok false: a conversa (ou a tarefa) sumiu e a execução já ficou gravada como
// pulada.
func (m *Modulo) contextoDe(ctx context.Context, tenantID, id pgtype.UUID, p pendente) (acao.Contexto, bool, error) {
	c := acao.Contexto{
		TenantID: tenantID, RegraID: p.regra.ID, ExecucaoID: id, RegraNome: p.regra.Nome,
		AlvoTipo: gatilho.Alvo(p.exec.AlvoTipo), TarefaID: p.exec.TarefaID, Fonte: p.exec.Fonte,
	}
	if c.AlvoTipo == gatilho.AlvoTarefa {
		return m.contextoDaTarefa(ctx, c, p)
	}
	conv, err := conversa.VerConversa(ctx, m.pool, tenantID, p.exec.ConversaID)
	if errors.Is(err, conversa.ErrNaoEncontrada) {
		return c, false, m.salvar(ctx, tenantID, id, completar(p.feitas, p.regra.Acoes, acao.Pulada, motivoConversaSumiu), time.Time{})
	}
	if err != nil {
		return c, false, fmt.Errorf("conversa da execução: %w", err)
	}
	c.ConversaID, c.ContatoID = conv.ID, conv.ContatoID
	return c, true, nil
}

func (m *Modulo) rodar(ctx context.Context, c acao.Contexto, p pendente) error {
	ctxRegra := gatilho.PorRegra(ctx)
	feitas := p.feitas
	for _, a := range p.regra.Acoes[len(feitas):] {
		r, err := m.acoes.Executar(ctxRegra, c, a)
		if err != nil {
			// O progresso fica gravado: a próxima tentativa não repete o que já saiu (item 12).
			return errors.Join(fmt.Errorf("ação %s: %w", a.Tipo, err), m.salvarProgresso(ctx, c.TenantID, c.ExecucaoID, feitas))
		}
		feitas = append(feitas, AcaoExecutada{Tipo: a.Tipo, Status: r.Status, Motivo: r.Motivo, EscolhidoID: r.Escolhido})
	}
	return m.salvar(ctx, c.TenantID, c.ExecucaoID, feitas, time.Time{})
}

// completar preenche as ações que faltam com o mesmo status e motivo.
func completar(feitas []AcaoExecutada, acoes []acao.Config, status, motivo string) []AcaoExecutada {
	todas := slices.Clone(feitas)
	for _, a := range acoes[len(feitas):] {
		todas = append(todas, AcaoExecutada{Tipo: a.Tipo, Status: status, Motivo: motivo})
	}
	return todas
}
