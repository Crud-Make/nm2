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

	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/processo"
)

// AvisoCliente é o worker do papel Aviso ao cliente: manda a novidade lida ao contato do processo (spec 026, parte F).
type AvisoCliente struct {
	river.WorkerDefaults[processo.AvisarMovimentacaoArgs]
	pool      *pgxpool.Pool
	conversas *conversa.Modulo
	template  TemplateDoAviso
	vetos     *Vetos
	consumo   consumo
	agora     func() time.Time // relógio do horário de envio e do pendente; o teste fixa um dia útil
}

// NewAvisoCliente monta o worker; os vetos usam o mesmo modelo, e o gasto deles soma no mês (spec 023).
func NewAvisoCliente(d Dependencias, template TemplateDoAviso) *AvisoCliente {
	return &AvisoCliente{
		pool: d.Pool, conversas: d.Conversas, template: template, vetos: NewVetos(d.Modelo),
		consumo: novoConsumo(d.Pool, d.TetoPadraoDolares), agora: time.Now,
	}
}

// Timeout cobre o classificador dos vetos e o envio à Meta.
func (*AvisoCliente) Timeout(*river.Job[processo.AvisarMovimentacaoArgs]) time.Duration {
	return 5 * time.Minute
}

// Work só avisa com os dois papéis ligados (cenário 37); o que não sai vai ao advogado (spec 027, cenários 4 e 5).
func (a *AvisoCliente) Work(ctx context.Context, job *river.Job[processo.AvisarMovimentacaoArgs]) error {
	tenant, mov, err := idsDoJob(job.Args.TenantID, job.Args.MovimentacaoID)
	if err != nil {
		return err
	}
	convite, pode, err := a.podeAvisar(ctx, tenant)
	if err != nil {
		return err
	}
	p, err := processo.AvisoDaMovimentacao(ctx, a.pool, tenant, mov)
	if errors.Is(err, processo.ErrNaoEncontrada) {
		return river.JobCancel(err)
	}
	// O Tipo vem antes do papel: só fica pendente quem tem o que avisar (sem Tipo, já avisada ou sem leitura lida).
	if err != nil || !p.ParaCliente() || p.Tipo == "" {
		return err
	}
	if !pode && !venceu(p.Data, a.agora()) { // parado: espera o papel até 7 dias (spec 027, cenário 5)
		return river.JobSnooze(esperaPendente)
	}
	if !pode {
		return a.desistir(ctx, tenant, p)
	}
	if p.Merito { // sentença e acórdão quem conta é o advogado (cenário 32)
		return a.falarComCliente(ctx, tenant, p, "Fale com o cliente: saiu "+nomeDoTipo(p.Tipo)+" no processo final "+p.NumeroFinal())
	}
	if len(p.Pendentes) == 0 {
		return nil
	}
	if espera := esperaDoHorario(a.agora()); espera > 0 {
		return river.JobSnooze(espera)
	}
	err = a.avisar(ctx, tenant, p, convite)
	if err != nil && ultimaTentativa(job.JobRow) { // avisar devolve a marca: nada saiu ao cliente
		return a.desistir(ctx, tenant, p)
	}
	return err
}

// desistir passa ao advogado o aviso que não vai sair: tentativas acabadas ou parado há mais de 7 dias.
func (a *AvisoCliente) desistir(ctx context.Context, tenant pgtype.UUID, p processo.ParaAvisar) error {
	slog.WarnContext(ctx, "agente.aviso.desistiu", "tenant_id", tenant.String(), "processo_id", p.ProcessoID.String())
	return a.falarComCliente(ctx, tenant, p, "Fale com o cliente: o aviso do processo final "+p.NumeroFinal()+" não saiu")
}

// podeAvisar: o Aviso ligado, o Leitor ligado e fora do teto do mês; devolve o convite publicado do Aviso.
func (a *AvisoCliente) podeAvisar(ctx context.Context, tenant pgtype.UUID) (string, bool, error) {
	if _, pode, err := papelLigado(ctx, a.pool, a.consumo, tenant, PapelLeitor); err != nil || !pode {
		return "", false, err
	}
	p, pode, err := papelLigado(ctx, a.pool, a.consumo, tenant, PapelAvisoCliente)
	return p.Instrucoes, pode, err
}

// avisar marca as movimentações antes do envio (update condicional: duas tentativas nunca levam a mesma) e desmarca
// se nada saiu, para a próxima tentativa (cenário 35).
func (a *AvisoCliente) avisar(ctx context.Context, tenant pgtype.UUID, p processo.ParaAvisar, convite string) error {
	// Bloqueado ou com opt-out (spec 008) não recebe, nem ganha conversa nova.
	err := contato.ConferirBloqueio(ctx, a.pool, tenant, p.ContatoID, pgtype.UUID{}, false)
	if errors.Is(err, contato.ErrBloqueado) {
		slog.InfoContext(ctx, "agente.aviso.pulado", "tenant_id", tenant.String(), "motivo", "bloqueado")
		return a.avisarPorFora(ctx, tenant, p)
	}
	if err != nil {
		return fmt.Errorf("conferir bloqueio: %w", err)
	}
	conv, err := a.conversaDoContato(ctx, tenant, p)
	if err != nil {
		return err
	}
	if conv.Atendimento == "humano" {
		return a.falarComCliente(ctx, tenant, p, "Fale com o cliente: novidade no processo final "+p.NumeroFinal())
	}
	marcadas, err := processo.MarcarAvisadas(ctx, a.pool, tenant, p.Leituras())
	if err != nil || len(marcadas) == 0 {
		return err
	}
	saiu, err := a.enviar(ctx, tenant, conv, p.ComSo(marcadas), convite)
	if saiu && err == nil {
		return nil
	}
	ctxDesfazer, cancelar := context.WithTimeout(context.WithoutCancel(ctx), prazoGravar)
	defer cancelar()
	return errors.Join(err, processo.DesmarcarAvisadas(ctxDesfazer, a.pool, tenant, marcadas))
}

// avisarPorFora fecha a leitura do contato bloqueado ou em opt-out (spec 051, cenário 3): marca como avisada, para não
// ficar pendente para sempre, e pede à equipe que avise por outro meio (informativo, não crítico).
func (a *AvisoCliente) avisarPorFora(ctx context.Context, tenant pgtype.UUID, p processo.ParaAvisar) error {
	if _, err := processo.MarcarAvisadas(ctx, a.pool, tenant, p.Leituras()); err != nil {
		return fmt.Errorf("marcar avisadas do bloqueado: %w", err)
	}
	err := aviso.Abrir(ctx, a.pool, aviso.Novo{
		TenantID: tenant, Tipo: aviso.FalarComCliente, Gravidade: aviso.Atencao, RefTipo: "processo", RefID: p.ProcessoID,
		Titulo: "Avise por fora: novidade no processo final " + p.NumeroFinal(),
		Corpo:  "O cliente está em opt-out ou bloqueado e não recebe mensagem automática; avise por outro meio.",
	})
	if err != nil {
		return fmt.Errorf("aviso do bloqueado: %w", err)
	}
	return nil
}

// conversaDoContato abre (ou acha) a conversa do contato no canal dele, como a de um lead.
func (a *AvisoCliente) conversaDoContato(ctx context.Context, tenant pgtype.UUID, p processo.ParaAvisar) (conversa.Resumo, error) {
	var c conversa.Resumo
	err := pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
		f, err := contato.LerFicha(ctx, tx, tenant, p.ContatoID)
		if err != nil {
			return err
		}
		id, err := conversa.IniciarLead(ctx, tx, tenant, p.ContatoID, f.Canal, "", "", "")
		if err != nil {
			return err
		}
		c, err = conversa.VerConversa(ctx, tx, tenant, id)
		return err
	})
	if err != nil {
		return conversa.Resumo{}, fmt.Errorf("conversa do aviso: %w", err)
	}
	return c, nil
}

// falarComCliente passa a notícia ao advogado pela Central; o aviso é um por processo enquanto aberto.
func (a *AvisoCliente) falarComCliente(ctx context.Context, tenant pgtype.UUID, p processo.ParaAvisar, titulo string) error {
	err := aviso.Abrir(ctx, a.pool, aviso.Novo{
		TenantID: tenant, Tipo: aviso.FalarComCliente, Gravidade: aviso.Atencao, RefTipo: "processo", RefID: p.ProcessoID,
		Titulo: titulo, Corpo: "O aviso automático não foi enviado; dê a notícia ao cliente.",
	})
	if err != nil {
		return fmt.Errorf("aviso falar com cliente: %w", err)
	}
	return nil
}

func nomeDoTipo(tipo string) string {
	if tipo == "acordao" {
		return "acórdão"
	}
	return "sentença"
}
